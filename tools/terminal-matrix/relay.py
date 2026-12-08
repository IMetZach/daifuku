#!/usr/bin/env python3
"""Transparent pty relay. Child output is appended to the log path in argv[1]."""
import fcntl
import os
import select
import signal
import struct
import sys
import termios
import tty

def main():
    log_path = sys.argv[1]
    cmd = sys.argv[2:]
    log = open(log_path, "wb", buffering=0)
    old = termios.tcgetattr(0)
    tty.setraw(0)
    master, slave = os.openpty()

    def set_size():
        packed = fcntl.ioctl(0, termios.TIOCGWINSZ, b"\0" * 8)
        fcntl.ioctl(slave if os.path.exists(f"/proc/self/fd/{slave}") else master, termios.TIOCSWINSZ, packed)
        try:
            fcntl.ioctl(master, termios.TIOCSWINSZ, packed)
        except OSError:
            pass

    try:
        packed = fcntl.ioctl(0, termios.TIOCGWINSZ, b"\0" * 8)
        fcntl.ioctl(slave, termios.TIOCSWINSZ, packed)
    except OSError:
        pass

    pid = os.fork()
    if pid == 0:
        os.setsid()
        os.dup2(slave, 0)
        os.dup2(slave, 1)
        os.dup2(slave, 2)
        os.close(master)
        os.execvp(cmd[0], cmd)
        os._exit(127)
    os.close(slave)

    def on_winch(_sig, _frm):
        try:
            packed = fcntl.ioctl(0, termios.TIOCGWINSZ, b"\0" * 8)
            fcntl.ioctl(master, termios.TIOCSWINSZ, packed)
            os.kill(pid, signal.SIGWINCH)
        except OSError:
            pass

    signal.signal(signal.SIGWINCH, on_winch)
    try:
        while True:
            try:
                readable, _, _ = select.select([0, master], [], [], 0.4)
            except InterruptedError:
                continue
            if not readable:
                wpid, _ = os.waitpid(pid, os.WNOHANG)
                if wpid == pid:
                    break
                continue
            if 0 in readable:
                try:
                    data = os.read(0, 4096)
                except OSError:
                    break
                if not data:
                    break
                os.write(master, data)
            if master in readable:
                try:
                    data = os.read(master, 4096)
                except OSError:
                    break
                if not data:
                    break
                log.write(data)
                os.write(1, data)
    finally:
        termios.tcsetattr(0, termios.TCSANOW, old)
        log.close()
        try:
            os.kill(pid, signal.SIGTERM)
        except OSError:
            pass

if __name__ == "__main__":
    main()
