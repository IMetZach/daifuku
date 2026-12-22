package widgets

import (
	"io"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/IMetZach/daifuku"
)

// Subprocess runs a command and streams its stdout, and by default its
// stderr, into an FDPlane. Close kills the process if it is still running.
//
// Wait, Done, ExitCode, ExitState, and Pid report the child without
// killing it. Signal, Terminate, and Kill send a signal. On Windows,
// Signal and Terminate act as Kill: the console has no POSIX signals
// other than a process kill. CloseGraceful sends Terminate, waits up to
// the timeout, then Kill.
//
// Stdin is closed unless SubprocessOptions.Stdin is set. SeparateStderr
// keeps stderr off the plane; Stderr returns the bytes collected so far.
type Subprocess struct {
	fd     *FDPlane
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stderr *os.File
	errBuf []byte
	errMu  sync.Mutex
	errWG  sync.WaitGroup

	mu      sync.Mutex
	done    chan struct{}
	waitErr error
	state   *os.ProcessState
	closed  bool
}

// SubprocessOptions is an FDPlane plus the child process environment.
// Env nil means the child inherits the current environment. Stdin opens
// a pipe the caller can write with Subprocess.Stdin. SeparateStderr
// leaves stderr off the plane.
type SubprocessOptions struct {
	FDOptions
	Env            []string
	Dir            string
	Stdin          bool
	SeparateStderr bool
}

// NewSubprocess starts name with args and streams its output. name empty
// returns ErrEmpty. The child is not run through a shell.
func NewSubprocess(plane *daifuku.Plane, name string, args []string, opts SubprocessOptions) (*Subprocess, error) {
	if plane == nil {
		return nil, ErrNilPlane
	}
	if name == "" {
		return nil, ErrEmpty
	}
	cmd := exec.Command(name, args...)
	cmd.Env = opts.Env
	cmd.Dir = opts.Dir
	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	cmd.Stdout = pw
	var errR, errW *os.File
	if opts.SeparateStderr {
		errR, errW, err = os.Pipe()
		if err != nil {
			pr.Close()
			pw.Close()
			return nil, err
		}
		cmd.Stderr = errW
	} else {
		cmd.Stderr = pw
	}
	var stdin io.WriteCloser
	if opts.Stdin {
		stdin, err = cmd.StdinPipe()
		if err != nil {
			pr.Close()
			pw.Close()
			if errR != nil {
				errR.Close()
				errW.Close()
			}
			return nil, err
		}
	}
	if err := cmd.Start(); err != nil {
		pr.Close()
		pw.Close()
		if errR != nil {
			errR.Close()
			errW.Close()
		}
		if stdin != nil {
			_ = stdin.Close()
		}
		return nil, err
	}
	pw.Close()
	if errW != nil {
		errW.Close()
	}
	s := &Subprocess{
		cmd:   cmd,
		stdin: stdin,
		done:  make(chan struct{}),
	}
	go s.reap()
	if errR != nil {
		s.stderr = errR
		s.errWG.Add(1)
		go s.readStderr()
	}
	fd, err := startFD(plane, pr, opts.FDOptions, func() {
		_ = s.Kill()
	}, nil)
	if err != nil {
		_ = s.Kill()
		_ = stdinClose(stdin)
		pr.Close()
		if errR != nil {
			errR.Close()
		}
		<-s.done
		return nil, err
	}
	s.fd = fd
	return s, nil
}

func stdinClose(w io.WriteCloser) error {
	if w == nil {
		return nil
	}
	return w.Close()
}

func (s *Subprocess) reap() {
	err := s.cmd.Wait()
	s.mu.Lock()
	s.waitErr = err
	s.state = s.cmd.ProcessState
	s.mu.Unlock()
	close(s.done)
}

func (s *Subprocess) readStderr() {
	defer s.errWG.Done()
	buf := make([]byte, 4096)
	for {
		n, err := s.stderr.Read(buf)
		if n > 0 {
			s.errMu.Lock()
			s.errBuf = append(s.errBuf, buf[:n]...)
			s.errMu.Unlock()
		}
		if err != nil {
			return
		}
	}
}

// Plane is the plane the subprocess draws on.
func (s *Subprocess) Plane() *daifuku.Plane {
	if s == nil || s.fd == nil {
		return nil
	}
	return s.fd.Plane()
}

// Close kills the process if it is still running, closes the pipes, and
// waits for the reader. It is safe to call more than once.
func (s *Subprocess) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		if s.fd != nil {
			return s.fd.Close()
		}
		return nil
	}
	s.closed = true
	s.mu.Unlock()
	_ = s.Kill()
	_ = stdinClose(s.stdin)
	var err error
	if s.fd != nil {
		err = s.fd.Close()
	}
	if s.stderr != nil {
		_ = s.stderr.Close()
		s.errWG.Wait()
	}
	if s.done != nil {
		<-s.done
	}
	return err
}

// CloseGraceful asks the child to exit, waits up to timeout, then kills
// it. On Windows, Terminate is Kill, so the child does not get a grace
// period. A non-positive timeout kills immediately. CloseGraceful then
// runs Close.
func (s *Subprocess) CloseGraceful(timeout time.Duration) error {
	if s == nil {
		return nil
	}
	select {
	case <-s.Done():
	default:
		if timeout <= 0 {
			_ = s.Kill()
		} else {
			_ = s.Terminate()
			timer := time.NewTimer(timeout)
			select {
			case <-s.Done():
				timer.Stop()
			case <-timer.C:
				_ = s.Kill()
			}
		}
	}
	return s.Close()
}

// Wait blocks until the child exits and returns the wait error. It does
// not kill the child. Close still kills a child that is running.
func (s *Subprocess) Wait() error {
	if s == nil || s.done == nil {
		return nil
	}
	<-s.done
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.waitErr
}

// Done is closed when the child has been waited on. A nil Subprocess
// returns a closed channel.
func (s *Subprocess) Done() <-chan struct{} {
	if s == nil || s.done == nil {
		ch := make(chan struct{})
		close(ch)
		return ch
	}
	return s.done
}

// ExitCode is the child's exit status. It is -1 while the child is still
// running, and also when the child was killed by a signal.
func (s *Subprocess) ExitCode() int {
	st := s.ExitState()
	if st == nil {
		return -1
	}
	return st.ExitCode()
}

// ExitState is the process state after Wait. It is nil while the child
// is still running.
func (s *Subprocess) ExitState() *os.ProcessState {
	if s == nil {
		return nil
	}
	select {
	case <-s.Done():
	default:
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// Pid is the child process id, or 0 if the process never started.
func (s *Subprocess) Pid() int {
	if s == nil || s.cmd == nil || s.cmd.Process == nil {
		return 0
	}
	return s.cmd.Process.Pid
}

// Signal sends sig to the child. On Windows, any signal other than a
// completed wait acts as Kill.
func (s *Subprocess) Signal(sig os.Signal) error {
	if s == nil || s.cmd == nil || s.cmd.Process == nil {
		return os.ErrProcessDone
	}
	select {
	case <-s.Done():
		return os.ErrProcessDone
	default:
	}
	if runtime.GOOS == "windows" {
		return s.cmd.Process.Kill()
	}
	return s.cmd.Process.Signal(sig)
}

// Terminate asks the child to exit. On Unix this is SIGTERM. On Windows
// it is Kill.
func (s *Subprocess) Terminate() error {
	if runtime.GOOS == "windows" {
		return s.Kill()
	}
	return s.Signal(syscall.SIGTERM)
}

// Kill force-stops the child. It is safe to call after the child exits.
func (s *Subprocess) Kill() error {
	if s == nil || s.cmd == nil || s.cmd.Process == nil {
		return nil
	}
	select {
	case <-s.Done():
		return nil
	default:
	}
	err := s.cmd.Process.Kill()
	if err != nil {
		select {
		case <-s.Done():
			return nil
		default:
		}
	}
	return err
}

// Stdin is the write end of the child's standard input. It is nil unless
// SubprocessOptions.Stdin was set. Close closes it.
func (s *Subprocess) Stdin() io.WriteCloser {
	if s == nil {
		return nil
	}
	return s.stdin
}

// Stderr returns the bytes collected from a separated stderr. Combined
// stderr is on the plane instead, and Stderr returns nil.
func (s *Subprocess) Stderr() []byte {
	if s == nil {
		return nil
	}
	s.errMu.Lock()
	defer s.errMu.Unlock()
	if s.errBuf == nil && s.stderr == nil {
		return nil
	}
	return append([]byte(nil), s.errBuf...)
}

// Lines returns the complete lines received so far.
func (s *Subprocess) Lines() []string {
	if s == nil || s.fd == nil {
		return nil
	}
	return s.fd.Lines()
}

// Text joins complete lines with '\n'.
func (s *Subprocess) Text() string {
	if s == nil || s.fd == nil {
		return ""
	}
	return s.fd.Text()
}

// Offer scrolls the output.
func (s *Subprocess) Offer(ev daifuku.Event) bool {
	if s == nil || s.fd == nil {
		return false
	}
	return s.fd.Offer(ev)
}

// Draw paints the visible output.
func (s *Subprocess) Draw() {
	if s != nil && s.fd != nil {
		s.fd.Draw()
	}
}

// SetFollow pins or releases the tail.
func (s *Subprocess) SetFollow(on bool) {
	if s != nil && s.fd != nil {
		s.fd.SetFollow(on)
	}
}

// Follow reports whether Draw pins the view to the newest line.
func (s *Subprocess) Follow() bool {
	if s == nil || s.fd == nil {
		return false
	}
	return s.fd.Follow()
}
