#!/usr/bin/env python3
"""Drive daifuku's examples inside real terminals and record pass/fail."""

import json
import os
import re
import shutil
import signal
import subprocess
import sys
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = Path(os.environ.get("DAIFUKU_ROOT", ""))
if not (ROOT / "go.mod").is_file():
    candidate = HERE
    for _ in range(4):
        if (candidate / "go.mod").is_file():
            ROOT = candidate
            break
        candidate = candidate.parent
    else:
        ROOT = Path("/agent/repos/daifuku")
HOME = Path(os.environ.get("MATRIX_HOME", "/tmp/daifuku-matrix"))
HOME.mkdir(parents=True, exist_ok=True)
OUT = HOME / "out"
PROBE = HERE / "probe"
BINS = Path(os.environ.get("MATRIX_BINS", "/tmp/df-bin"))
PRELUDE = HERE / "prelude.sh"
RELAY = HERE / "relay.py"
DISPLAY = ":99"

# The third number is not the assertion. The width probe compares the
# cursor to daifuku.Columns for the profile it detected, including a
# mode-2027 reply. WezTerm, foot, and tmux cluster the ZWJ family to 2.
# Screen, xterm, kitty, and alacritty sum code points (6) unless that
# query says the mode is set.
SAMPLES = [
    ("ascii", "A", 1),
    ("cjk", "あ", 2),
    ("cjk-run", "日本語", 6),
    ("precomposed", "café", 4),
    ("combining", "e\u0301", 1),
    ("emoji", "😀", 2),
    ("zwj", "👨‍👩‍👧", 0),
]


def child_env():
    env = os.environ.copy()
    for key in (
        "NO_COLOR",
        "DAIFUKU_PROFILE",
        "TMUX",
        "TMUX_PANE",
        "STY",
        "WT_SESSION",
        "COLORTERM",
        "TERM_PROGRAM",
        # A stale Wayland socket makes kitty and alacritty skip X11 and exit.
        # foot sets WAYLAND_DISPLAY itself, after this copy.
        "WAYLAND_DISPLAY",
    ):
        env.pop(key, None)
    env["LANG"] = "en_US.UTF-8"
    env["LC_ALL"] = "en_US.UTF-8"
    env["DISPLAY"] = DISPLAY
    env["LIBGL_ALWAYS_SOFTWARE"] = "1"
    env["GALLIUM_DRIVER"] = "llvmpipe"
    env["XDG_RUNTIME_DIR"] = "/tmp/xdg-runtime-matrix"
    env["TERM"] = "xterm-256color"
    env["WEZTERM_CONFIG_FILE"] = str(HOME / "wezterm.lua")
    Path(env["XDG_RUNTIME_DIR"]).mkdir(parents=True, exist_ok=True)
    os.chmod(env["XDG_RUNTIME_DIR"], 0o700)
    return env


def run(cmd, timeout=20, check=False):
    return subprocess.run(
        cmd,
        capture_output=True,
        text=True,
        timeout=timeout,
        env=child_env(),
        check=check,
    )


def strip_ansi(text):
    text = text.replace("\r", "")
    out = []
    i = 0
    while i < len(text):
        if text[i] == "\x1b":
            if i + 1 < len(text) and text[i + 1] == "[":
                i += 2
                while i < len(text) and not (0x40 <= ord(text[i]) <= 0x7e):
                    i += 1
                i += 1
                continue
            if i + 1 < len(text) and text[i + 1] == "#":
                i += 3
                continue
            # ESC ( B / ESC ) 0 designate a character set. The final byte is
            # not a CSI, so swallowing only ESC and the intermediate leaves it.
            if i + 2 < len(text) and text[i + 1] in "()":
                i += 3
                continue
            i += 2
            continue
        out.append(text[i])
        i += 1
    return "".join(out)


def xterm_plain(raw):
    # Media copy is UTF-8. A latin1 decode turns ● into â and CJK into mojibake.
    return strip_ansi(raw.decode("utf-8", "replace"))


IDENT = re.compile(
    r"^(\S+)  ((?:no color|truecolor|\d+ colors))  (\d+)x(\d+)\s*$",
    re.M,
)


def parse_ident(text):
    m = IDENT.search(text)
    if not m:
        return None
    return {"name": m.group(1), "colors": m.group(2), "w": int(m.group(3)), "h": int(m.group(4))}


class Report:
    def __init__(self, name, version):
        self.name = name
        self.version = version
        self.checks = []

    def check(self, name, ok, detail):
        detail = "" if detail is None else str(detail)
        if len(detail) > 6000:
            detail = detail[:3000] + "\n…\n" + detail[-2000:]
        self.checks.append({"name": name, "pass": bool(ok), "detail": detail})
        flag = "PASS" if ok else "FAIL"
        one = detail.replace("\n", " | ")
        if len(one) > 240:
            one = one[:240] + "…"
        print(f"  [{flag}] {self.name} {name}: {one}", flush=True)

    @property
    def ok(self):
        return all(c["pass"] for c in self.checks)


class Driver:
    name = "driver"
    mouse = True
    focus = True
    pixels = False
    clusters = False
    version = ""

    def _width_mode(self):
        return "cluster" if self.clusters else "codepoints"

    def __init__(self):
        self.art = OUT / self.name
        if self.art.exists():
            shutil.rmtree(self.art)
        self.art.mkdir(parents=True)
        self.procs = []

    def start(self, argv):
        raise NotImplementedError

    def plain(self):
        raise NotImplementedError

    def ansi(self):
        return self.plain()

    def key(self, key):
        raise NotImplementedError

    def paste(self, text):
        raise NotImplementedError

    def click(self):
        raise NotImplementedError

    def resize(self):
        raise NotImplementedError

    def blur(self):
        raise NotImplementedError

    def focus_back(self):
        raise NotImplementedError

    def close(self):
        for proc in self.procs:
            if proc.poll() is None:
                proc.kill()
        self.procs = []

    def wait_text(self, needle, timeout=5):
        last = ""
        end = time.time() + timeout
        while time.time() < end:
            last = self.plain()
            if needle in last:
                return last
            time.sleep(0.12)
        return last

    def launch_error(self, exc):
        return f"{type(exc).__name__}: {exc}"


class Tmux(Driver):
    name = "tmux"
    mouse = True
    focus = True
    pixels = False
    ansi_color = True

    def __init__(self):
        super().__init__()
        self.sock = "daifuku-matrix"
        self.bin = "/usr/bin/tmux"
        self.conf = HOME / "tmux.conf"
        self.conf.write_text(
            "\n".join(
                [
                    "set -g default-terminal screen",
                    "set -g mouse off",
                    "set -g escape-time 10",
                    "set -g focus-events on",
                    "set -g status off",
                    "set -g remain-on-exit on",
                    "set -g history-limit 10",
                    "set -sg assume-paste-time 1",
                    "set -g set-clipboard off",
                    "",
                ]
            )
        )
        self.version = run([self.bin, "-V"]).stdout.strip()
        self._client = None
        self._client_master = None
        self._kill()

    def _tm(self, *args, timeout=10):
        return run([self.bin, "-L", self.sock, "-f", str(self.conf), *args], timeout=timeout)

    def _kill(self):
        subprocess.run([self.bin, "-L", self.sock, "kill-server"], capture_output=True, env=child_env())

    def start(self, argv):
        self._drop_client()
        self._kill()
        cmd = " ".join(_quote(a) for a in argv)
        result = self._tm("new-session", "-d", "-s", "m", "-x", "100", "-y", "32", cmd)
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or result.stdout)
        time.sleep(0.25)

    def plain(self):
        result = self._tm("capture-pane", "-t", "m:0.0", "-p", "-N")
        return result.stdout.replace("\r", "")

    def ansi(self):
        result = self._tm("capture-pane", "-t", "m:0.0", "-e", "-p", "-N")
        return result.stdout

    def key(self, key):
        # Literal characters. "Enter" and "q" are sent as themselves.
        if key == "Enter":
            self._tm("send-keys", "-t", "m:0.0", "Enter")
        else:
            self._tm("send-keys", "-t", "m:0.0", "-l", key)

    def line(self, text):
        self.key(text)
        self.key("Enter")

    def paste(self, text):
        self._tm("set-buffer", "-b", "dfpaste", text)
        # The default binding is paste-buffer -p. -p emits the brackets
        # only when the pane has turned bracketed paste on.
        result = self._tm("paste-buffer", "-p", "-t", "m:0.0", "-b", "dfpaste")
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip())

    def click(self):
        # SGR left press at cell (8, 6), 1-based. tmux has no pointer here;
        # send-keys delivers the report on the pane's input, which is the
        # path a mouse-tracking client uses once 1006 is on.
        seq = "\x1b[<0;8;6M"
        hx = [f"{b:02x}" for b in seq.encode()]
        result = self._tm("send-keys", "-t", "m:0.0", "-H", *hx)
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip())

    def resize(self):
        self._tm("resize-window", "-t", "m", "-x", "110", "-y", "36")

    def _attach_client(self):
        if self._client and self._client.poll() is None:
            return
        import pty
        import tty
        import fcntl
        import termios
        import struct

        master, slave = pty.openpty()
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 32, 100, 0, 0))
        tty.setraw(slave)
        env = child_env()
        env["TERM"] = "xterm-256color"
        proc = subprocess.Popen(
            [self.bin, "-L", self.sock, "-f", str(self.conf), "attach", "-t", "m"],
            stdin=slave,
            stdout=slave,
            stderr=subprocess.DEVNULL,
            env=env,
        )
        self._client = proc
        self._client_master = master
        time.sleep(0.35)
        if proc.poll() is not None:
            raise RuntimeError(f"tmux attach exited {proc.returncode}")

    def _client_write(self, data):
        self._attach_client()
        os.write(self._client_master, data)
        time.sleep(0.25)

    def blur(self):
        # An attached client starts focused. Focus-out is what the outer
        # terminal sends; tmux forwards it because the app enabled 1004.
        self._client_write(b"\x1b[O")

    def focus_back(self):
        self._client_write(b"\x1b[I")

    def _drop_client(self):
        if self._client and self._client.poll() is None:
            self._client.kill()
        if self._client_master is not None:
            try:
                os.close(self._client_master)
            except OSError:
                pass
            self._client_master = None
        self._client = None

    def close(self):
        self._drop_client()
        self._kill()


class Screen(Driver):
    name = "screen"
    mouse = False
    focus = False
    pixels = False

    def __init__(self):
        super().__init__()
        self.session = "dfmatrix"
        self.version = run(["screen", "--version"]).stdout.strip().splitlines()[0]
        self.rc = HOME / "screenrc"
        self.rc.write_text(
            "startup_message off\naltscreen on\ndefutf8 on\ndefencoding utf8\ndeflogin off\nshell bash\nlogfile flush 0\n"
        )
        self._quit()

    def _sx(self, *args):
        return run(["screen", "-S", self.session, "-X", *args])

    def _quit(self):
        subprocess.run(["screen", "-S", self.session, "-X", "quit"], capture_output=True, env=child_env())

    def start(self, argv):
        self._quit()
        time.sleep(0.1)
        result = run(["screen", "-U", "-c", str(self.rc), "-dmS", self.session, "bash", "--noprofile", "--norc"])
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "screen failed to start")
        time.sleep(0.25)
        # Detached GNU screen ignores `width -w` (stty stays 24 80). The
        # window's pty does honor stty/TIOCSWINSZ from the shell inside it.
        tty = self.art / "tty"
        if tty.exists():
            tty.unlink()
        # hardcopy replaces codepoints above U+00FF with 0xFF even when the
        # window is UTF-8 (info reports "flow UTF-8", and CPR widths match).
        # The session log is the raw UTF-8 stream the window received.
        log = self.art / "screen.log"
        self._sx("log", "off")
        log.write_bytes(b"")
        self._sx("logfile", str(log))
        self._sx("log", "on")
        cmd = " ".join(_quote(a) for a in argv)
        self._stuff(f"stty rows 32 cols 100; tty > {_quote(str(tty))}; exec {cmd}\r")
        time.sleep(0.35)

    def _stuff(self, text):
        result = self._sx("stuff", text)
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "stuff failed")

    def _hardcopy(self):
        path = self.art / "hardcopy.txt"
        if path.exists():
            path.unlink()
        self._sx("hardcopy", str(path))
        time.sleep(0.05)
        if not path.exists():
            return ""
        # 0xFF is screen's hardcopy stand-in for a codepoint above U+00FF.
        data = path.read_bytes().replace(b"\x00", b"")
        return data.decode("utf-8", "replace").replace("\r", "")

    def _log_text(self):
        log = self.art / "screen.log"
        if not log.exists() or log.stat().st_size == 0:
            return ""
        result = run([str(PROBE), "decode", str(log), self._width_mode()], timeout=8)
        if result.returncode != 0:
            return ""
        return result.stdout

    def plain(self):
        # hardcopy is the real visible buffer (alt-screen restore included)
        # but it cannot export non-latin1 text. Fall back to the session log
        # when the copy is empty or contains that replacement.
        hard = self._hardcopy()
        if hard.strip() and "\ufffd" not in hard and "\u00ff" not in hard:
            return hard
        decoded = self._log_text()
        if decoded.strip():
            return decoded
        return hard

    def key(self, key):
        if key == "Enter":
            self._stuff("\r")
        else:
            self._stuff(key)

    def paste(self, text):
        buf = self.art / "pastebuf"
        buf.write_bytes(text.encode())
        read = self._sx("readbuf", str(buf))
        pasted = self._sx("paste", ".")
        if read.returncode != 0 or pasted.returncode != 0:
            raise RuntimeError((read.stderr or "") + (pasted.stderr or ""))

    def click(self):
        raise RuntimeError("screen profile does not enable SGR mouse")

    def resize(self):
        tty_path = self.art / "tty"
        end = time.time() + 2
        while time.time() < end and not tty_path.exists():
            time.sleep(0.05)
        if not tty_path.exists():
            raise RuntimeError("screen tty was not published")
        tty = tty_path.read_text().strip()
        import fcntl
        import struct
        import termios

        fd = os.open(tty, os.O_RDWR | os.O_NOCTTY)
        try:
            fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", 28, 90, 0, 0))
        finally:
            os.close(fd)

    def blur(self):
        raise RuntimeError("screen profile does not enable focus events")

    def focus_back(self):
        pass

    def close(self):
        self._quit()


class X11(Driver):
    pixels = True
    mouse = True
    focus = True
    ansi_color = True

    def __init__(self):
        super().__init__()
        self.proc = None
        self.wid = None
        self.tty_path = self.art / "tty"
        self.dump_path = self.art / "dump.txt"
        self._other = None

    def popen(self, cmd):
        proc = subprocess.Popen(cmd, env=child_env(), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        self.procs.append(proc)
        self.proc = proc
        return proc

    def wait_wid(self, timeout=8):
        end = time.time() + timeout
        last = ""
        while time.time() < end:
            if self.proc and self.proc.poll() is not None:
                raise RuntimeError(f"process exited {self.proc.returncode} before a window appeared")
            found = self.find_window()
            if found:
                self.wid = found
                return found
            time.sleep(0.1)
            last = found or last
        raise RuntimeError("no X window")

    def find_window(self):
        return None

    def activate(self):
        result = run(["xdotool", "windowactivate", "--sync", self.wid])
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "windowactivate failed")

    def key(self, key):
        self.activate()
        # Real key to the focused window. XTEST, not a synthetic send to xterm.
        result = run(["xdotool", "key", "--", key if key != "Enter" else "Return"])
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "xdotool key failed")

    def paste(self, text):
        subprocess.run(["xclip", "-selection", "clipboard", "-d", DISPLAY], input=text.encode(), check=False)
        subprocess.run(["xclip", "-selection", "primary", "-d", DISPLAY], input=text.encode(), check=False)
        self.activate()
        result = run(["xdotool", "key", "--", self.paste_chord])
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "paste chord failed")

    paste_chord = "shift+Insert"

    def click(self):
        self.activate()
        run(["xdotool", "mousemove", "--window", self.wid, "240", "220"])
        result = run(["xdotool", "click", "1"])
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "click failed")

    def resize(self):
        result = run(["xdotool", "windowsize", self.wid, "1150", "760"])
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "windowsize failed")

    def blur(self):
        self._other = subprocess.Popen(
            ["xterm", "-geometry", "40x8+10+10", "-T", "daifuku-other", "-e", "sleep", "40"],
            env=child_env(),
        )
        self.procs.append(self._other)
        end = time.time() + 5
        other = None
        while time.time() < end:
            result = run(["xdotool", "search", "--name", "daifuku-other"])
            ids = result.stdout.split()
            if ids:
                other = ids[-1]
                break
            time.sleep(0.1)
        if not other:
            raise RuntimeError("blur window did not appear")
        result = run(["xdotool", "windowactivate", "--sync", other])
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "could not focus the other window")
        time.sleep(0.2)

    def focus_back(self):
        self.activate()
        time.sleep(0.15)

    def sample(self):
        info = run(["xwininfo", "-id", self.wid]).stdout
        vals = {}
        for line in info.splitlines():
            line = line.strip()
            for label, key in (
                ("Width:", "w"),
                ("Height:", "h"),
                ("Absolute upper-left X:", "x"),
                ("Absolute upper-left Y:", "y"),
            ):
                if line.startswith(label):
                    vals[key] = int(line.split()[-1])
        cx = vals["x"] + vals["w"] // 2
        cy = vals["y"] + vals["h"] // 2
        raw = self.art / "sample.rgb"
        grab = subprocess.run(
            [
                "ffmpeg",
                "-y",
                "-loglevel",
                "error",
                "-f",
                "x11grab",
                "-video_size",
                "24x24",
                "-i",
                f"{DISPLAY}+{cx-12},{cy-12}",
                "-frames:v",
                "1",
                "-f",
                "rawvideo",
                "-pix_fmt",
                "rgb24",
                str(raw),
            ],
            capture_output=True,
            timeout=10,
        )
        if grab.returncode != 0:
            raise RuntimeError(grab.stderr.decode()[-400:])
        data = raw.read_bytes()
        n = len(data) // 3
        if n == 0:
            raise RuntimeError("empty screenshot")
        r = sum(data[0::3]) / n
        g = sum(data[1::3]) / n
        b = sum(data[2::3]) / n
        return r, g, b

    def close(self):
        super().close()
        self.wid = None


class XTerm(X11):
    name = "xterm"
    paste_chord = "shift+Insert"
    # xterm_extra is inserted before -geometry. The graphics pass sets
    # ("-ti", "vt340") so a Sixel-enabled build advertises feature 4.
    xterm_extra = ()

    def __init__(self):
        super().__init__()
        self.version = run(["xterm", "-version"]).stderr.strip() or run(["xterm", "-version"]).stdout.strip()

    def start(self, argv):
        self.dump_path.write_bytes(b"")
        if self.tty_path.exists():
            self.tty_path.unlink()
        script = self.art / "cmd.sh"
        script.write_text("#!/bin/bash\ntty > " + _quote(str(self.tty_path)) + "\nexec \"$@\"\n")
        script.chmod(0o755)
        self.popen(
            [
                "xterm",
                *self.xterm_extra,
                "-geometry",
                "100x32+50+40",
                "-u8",
                "-fa",
                "DejaVu Sans Mono",
                "-fs",
                "12",
                "-bg",
                "black",
                "-fg",
                "white",
                "-T",
                "daifuku-matrix",
                "-xrm",
                f"XTerm*printerCommand: cat > {self.dump_path}",
                "-xrm",
                "XTerm*printAttributes: 2",
                "-e",
                "bash",
                str(script),
                *argv,
            ]
        )
        self.wait_wid()
        end = time.time() + 4
        while time.time() < end and not self.tty_path.exists():
            time.sleep(0.05)
        if not self.tty_path.exists():
            raise RuntimeError("xterm tty path was not published")

    def find_window(self):
        result = run(["xdotool", "search", "--name", "daifuku-matrix"])
        ids = result.stdout.split()
        return ids[-1] if ids else None

    def plain(self):
        return xterm_plain(self._dump())

    def ansi(self):
        return self._dump().decode("utf-8", "replace")

    def _dump(self):
        self.dump_path.write_bytes(b"")
        tty = self.tty_path.read_text().strip()
        with open(tty, "wb", buffering=0) as fh:
            fh.write(b"\x1b[0i")
        end = time.time() + 2
        data = b""
        while time.time() < end:
            time.sleep(0.1)
            data = self.dump_path.read_bytes()
            if len(data) > 16:
                time.sleep(0.1)
                return self.dump_path.read_bytes()
        return data


class Kitty(X11):
    name = "kitty"
    paste_chord = "ctrl+shift+v"

    def __init__(self):
        super().__init__()
        self.version = run(["kitty", "--version"]).stdout.strip()
        self.sock = str(HOME / "kitty.sock")

    def start(self, argv):
        if Path(self.sock).exists():
            Path(self.sock).unlink()
        self.popen(
            [
                "kitty",
                "--config",
                "NONE",
                "--listen-on",
                f"unix:{self.sock}",
                "-o",
                "allow_remote_control=yes",
                "-o",
                "font_family=DejaVu Sans Mono",
                "-o",
                "font_size=12",
                "-o",
                "confirm_os_window_close=0",
                "-o",
                "enable_audio_bell=no",
                "-o",
                "background=#000000",
                "-o",
                "initial_window_width=100c",
                "-o",
                "initial_window_height=32c",
                "-T",
                "daifuku-matrix",
                *argv,
            ]
        )
        self.wait_wid()
        end = time.time() + 4
        while time.time() < end and not Path(self.sock).exists():
            time.sleep(0.05)
        if not Path(self.sock).exists():
            raise RuntimeError("kitty remote-control socket was not created")

    def find_window(self):
        result = run(["xdotool", "search", "--name", "daifuku-matrix"])
        ids = result.stdout.split()
        return ids[-1] if ids else None

    def plain(self):
        return strip_ansi(self.ansi())

    def ansi(self):
        last = "kitten get-text failed"
        for _ in range(15):
            result = run(
                ["kitten", "@", "--to", f"unix:{self.sock}", "get-text", "--extent", "screen", "--ansi"],
                timeout=8,
            )
            if result.returncode == 0 and result.stdout:
                return result.stdout
            last = (result.stderr or result.stdout or "empty").strip()
            time.sleep(0.15)
        raise RuntimeError(last)


class Wez(X11):
    name = "wezterm"
    paste_chord = "ctrl+shift+v"

    def __init__(self):
        super().__init__()
        self.version = run(["wezterm", "--version"]).stdout.strip()
        (HOME / "wezterm.lua").write_text(
            """
local wezterm = require 'wezterm'
return {
  front_end = 'Software',
  enable_wayland = false,
  term = 'wezterm',
  font = wezterm.font('DejaVu Sans Mono'),
  font_size = 12,
  enable_tab_bar = false,
  initial_cols = 100,
  initial_rows = 32,
  window_decorations = 'NONE',
  audible_bell = 'Disabled',
  colors = { background = 'black' },
}
"""
        )

    def start(self, argv):
        # `wezterm cli` defaults to the mux socket. This GUI listens on
        # gui-sock-<pid> and is not that socket. Drop leftovers so the next
        # gui-sock we see belongs to this process.
        subprocess.run(["pkill", "-x", "wezterm-gui"], capture_output=True)
        subprocess.run(["pkill", "-x", "wezterm-mux-server"], capture_output=True)
        runtime = Path("/tmp/xdg-runtime-matrix/wezterm")
        if runtime.exists():
            shutil.rmtree(runtime, ignore_errors=True)
        self.gui_sock = None
        self.popen(
            ["wezterm", "start", "--always-new-process", "--class", "wezmatrix", "--", *argv]
        )
        self.wait_wid()
        self._wait_sock()

    def _wait_sock(self):
        runtime = Path("/tmp/xdg-runtime-matrix/wezterm")
        end = time.time() + 5
        while time.time() < end:
            socks = sorted(runtime.glob("gui-sock-*")) if runtime.exists() else []
            if socks:
                self.gui_sock = str(socks[-1])
                return
            time.sleep(0.1)
        raise RuntimeError("wezterm gui socket was not created")

    def _cli(self, *args, timeout=8):
        if not self.gui_sock:
            self._wait_sock()
        env = child_env()
        env["WEZTERM_UNIX_SOCKET"] = self.gui_sock
        return subprocess.run(
            ["wezterm", "cli", "--no-auto-start", *args],
            capture_output=True,
            text=True,
            timeout=timeout,
            env=env,
        )

    def find_window(self):
        result = run(["xdotool", "search", "--class", "wezmatrix"])
        ids = result.stdout.split()
        return ids[-1] if ids else None

    def _pane(self):
        last = "wezterm cli list returned no panes"
        for _ in range(15):
            result = self._cli("list", "--format", "json")
            if result.returncode == 0 and result.stdout.strip():
                rows = json.loads(result.stdout)
                if rows:
                    return str(rows[-1]["pane_id"])
            last = (result.stderr or result.stdout or last).strip()
            time.sleep(0.15)
        raise RuntimeError(last)

    def plain(self):
        return strip_ansi(self.ansi())

    def ansi(self):
        pane = self._pane()
        result = self._cli("get-text", "--escapes", "--pane-id", pane)
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "wezterm get-text failed")
        return result.stdout

    def paste(self, text):
        # wezterm wraps this in bracketed-paste markers when 2004 is on.
        pane = self._pane()
        result = self._cli("send-text", "--pane-id", pane, text)
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "wezterm send-text failed")


class RelayTerm(X11):
    """Terminals without a screen-text API. A pty relay records the child bytes."""

    def __init__(self):
        super().__init__()
        self.log_path = self.art / "relay.log"

    def relay_argv(self, argv):
        if self.log_path.exists():
            self.log_path.unlink()
        return [sys.executable, str(RELAY), str(self.log_path), *argv]

    def plain(self):
        if not self.log_path.exists():
            return ""
        result = run([str(PROBE), "decode", str(self.log_path), self._width_mode()], timeout=8)
        if result.returncode != 0:
            raise RuntimeError(result.stderr.strip() or "decode failed")
        return result.stdout

    def ansi(self):
        if not self.log_path.exists():
            return ""
        return self.log_path.read_bytes().decode("latin1", "replace")


class Alacritty(RelayTerm):
    name = "alacritty"
    paste_chord = "ctrl+shift+v"

    def __init__(self):
        super().__init__()
        self.version = run(["alacritty", "--version"]).stdout.strip() or run(["alacritty", "--version"]).stderr.strip()
        (HOME / "alacritty.toml").write_text(
            """
[window]
dimensions = { columns = 100, lines = 32 }
[font]
size = 12.0
normal = { family = "DejaVu Sans Mono" }
[colors.primary]
background = "#000000"
[env]
TERM = "alacritty"
"""
        )

    def start(self, argv):
        self.popen(
            [
                "alacritty",
                "--config-file",
                str(HOME / "alacritty.toml"),
                "--title",
                "daifuku-matrix",
                "-e",
                *self.relay_argv(argv),
            ]
        )
        self.wait_wid()

    def find_window(self):
        result = run(["xdotool", "search", "--name", "daifuku-matrix"])
        ids = result.stdout.split()
        return ids[-1] if ids else None


class Foot(RelayTerm):
    name = "foot"
    clusters = True
    paste_chord = "ctrl+shift+v"

    def paste(self, text):
        # foot reads the Wayland clipboard of its weston compositor, not the
        # X selection xclip writes.
        env = child_env()
        env["WAYLAND_DISPLAY"] = "footmatrix"
        # wl-copy forks a clipboard server and keeps the inherited pipes open.
        # Capturing its output waits forever. Detach it.
        copied = subprocess.Popen(
            ["wl-copy", "--", text],
            env=env,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
            start_new_session=True,
        )
        try:
            code = copied.wait(timeout=2)
        except subprocess.TimeoutExpired:
            code = 0
        if code not in (0, None):
            raise RuntimeError(f"wl-copy exited {code}")
        time.sleep(0.3)
        self.activate()
        # Weston on Xvfb ignores the first couple of XTEST chords while the
        # X window is taking keyboard focus. The clipboard is already set;
        # repeat the real paste chord until one lands.
        for _ in range(5):
            result = run(["xdotool", "key", "--clearmodifiers", "ctrl+shift+v"])
            if result.returncode != 0:
                raise RuntimeError(result.stderr.strip() or "paste chord failed")
            time.sleep(0.35)

    def __init__(self):
        super().__init__()
        self.version = run(["foot", "--version"]).stdout.strip()
        self.weston = None

    def start(self, argv):
        self._stop_weston()
        log = self.art / "weston.log"
        self.weston = subprocess.Popen(
            [
                "weston",
                "--backend=x11",
                "--renderer=pixman",
                "--socket=footmatrix",
                "--width=1200",
                "--height=800",
                "--no-config",
            ],
            env=child_env(),
            stdout=log.open("w"),
            stderr=subprocess.STDOUT,
        )
        self.procs.append(self.weston)
        time.sleep(0.7)
        if self.weston.poll() is not None:
            raise RuntimeError(log.read_text()[-800:])
        env = child_env()
        env["WAYLAND_DISPLAY"] = "footmatrix"
        self.proc = subprocess.Popen(
            ["foot", "-F", "--term=foot", "bash", "-c", "exec \"$@\"", "foot", *self.relay_argv(argv)],
            env=env,
        )
        self.procs.append(self.proc)
        # The X window belongs to weston.
        end = time.time() + 6
        while time.time() < end:
            result = run(["xdotool", "search", "--class", "weston"])
            ids = result.stdout.split()
            if not ids:
                result = run(["xdotool", "search", "--name", "weston"])
                ids = result.stdout.split()
            if ids and self.proc.poll() is None:
                self.wid = ids[-1]
                return
            if self.proc.poll() is not None:
                err = (self.art / "weston.log").read_text()[-500:]
                raise RuntimeError(f"foot exited {self.proc.returncode} {err}")
            time.sleep(0.1)
        raise RuntimeError("weston window did not appear")

    def find_window(self):
        return self.wid

    def _stop_weston(self):
        subprocess.run(["pkill", "-f", "weston --backend=x11"], capture_output=True)

    def close(self):
        super().close()
        self._stop_weston()


def _quote(text):
    return "'" + text.replace("'", "'\\''") + "'"


def ensure_display():
    if subprocess.run(["pgrep", "-f", "Xvfb :99"], capture_output=True).returncode != 0:
        subprocess.Popen(
            ["Xvfb", ":99", "-screen", "0", "1400x900x24", "-ac", "+extension", "GLX", "+render", "-noreset"],
            stdout=open("/tmp/xvfb.log", "w"),
            stderr=subprocess.STDOUT,
        )
        time.sleep(0.4)
    if subprocess.run(["pgrep", "-x", "openbox"], capture_output=True).returncode != 0:
        subprocess.Popen(["openbox"], env=child_env(), stdout=open("/tmp/openbox.log", "w"), stderr=subprocess.STDOUT)
        time.sleep(0.4)


def bytes_of(drv, program, seconds=1):
    log = drv.art / f"{Path(program).name}.ts"
    if log.exists():
        log.unlink()
    drv.start(["script", "-q", "-e", "-f", "-c", f"timeout {seconds} {program}", str(log)])
    end = time.time() + seconds + 4
    data = b""
    while time.time() < end:
        if log.exists() and log.stat().st_size > 0:
            time.sleep(seconds + 0.4)
            data = log.read_bytes()
            break
        time.sleep(0.1)
    drv.close()
    return data


def test_width(drv, rep):
    path = drv.art / "width.json"
    launch_error = None
    try:
        drv.start([str(PROBE), "width", str(path)])
    except Exception as exc:
        # The probe exits as soon as it has written JSON. A GUI terminal can
        # close before wait_wid sees the window. The file is the result.
        launch_error = exc
    end = time.time() + 8
    while time.time() < end and not path.exists():
        time.sleep(0.1)
    if not path.exists():
        detail = drv.launch_error(launch_error) if launch_error else "width probe produced no JSON"
        rep.check("unicode-width", False, detail)
        drv.close()
        return
    rows = json.loads(path.read_text())
    by = {row["name"]: row for row in rows}
    for name, _sample, _want in SAMPLES:
        row = by.get(name)
        if row is None:
            rep.check(f"width-{name}", False, "missing from probe output")
            continue
        detail = json.dumps(row, ensure_ascii=False)
        rep.check(f"width-{name}", bool(row.get("ok")), detail)


def test_showcase(drv, rep, expect):
    try:
        drv.start([str(BINS / "showcase")])
        text = drv.wait_text("daifuku showcase", 6)
    except Exception as exc:
        rep.check("showcase-launch", False, drv.launch_error(exc))
        drv.close()
        return
    ident = parse_ident(text)
    if expect.get("name"):
        ok = ident is not None and ident["name"] == expect["name"] and ident["colors"] == expect["colors"]
        rep.check("profile", ok, text)
    else:
        ok = ident is not None and ident["name"] in expect["name_in"]
        rep.check("profile", ok, text)
        if ident:
            expect = dict(expect)
            expect["name"] = ident["name"]
            expect["colors"] = ident["colors"]
    if drv.mouse:
        try:
            drv.click()
            # A click's last event is the release. Any SGR mouse report counts.
            text = ""
            end = time.time() + 3
            while time.time() < end:
                text = drv.plain()
                if "mouse press" in text or "mouse release" in text or "mouse drag" in text:
                    break
                time.sleep(0.12)
            ok = "mouse press" in text or "mouse release" in text or "mouse drag" in text
            rep.check("mouse-sgr", ok, text)
        except Exception as exc:
            rep.check("mouse-sgr", False, drv.launch_error(exc))
    else:
        time.sleep(0.3)
        text = drv.plain()
        rep.check("mouse-not-enabled", "mouse press" not in text, text)
    if expect.get("paste", True):
        try:
            drv.paste("hello-paste")
            text = drv.wait_text("paste hello-paste", 6)
            rep.check("paste", "paste hello-paste" in text, text)
        except Exception as exc:
            rep.check("paste", False, drv.launch_error(exc) + "\n" + drv.plain())
    else:
        try:
            drv.paste("hello-paste")
            time.sleep(0.8)
            text = drv.plain()
            # Screen accepts mode 2004 and still pastes raw text. The
            # profile leaves the mode off, so this must not become a
            # PasteEvent. Keystrokes from that paste are ignored.
            rep.check("paste-unsupported", "paste hello-paste" not in text and "paste" in text, text)
        except Exception as exc:
            rep.check("paste-unsupported", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    if drv.focus:
        try:
            drv.blur()
            text = drv.wait_text("blurred", 3)
            rep.check("focus-out", "blurred" in text, text)
            drv.focus_back()
            text = drv.wait_text("focused", 3)
            # The line is "focused   q or ...". "blurred" must be gone.
            rep.check("focus-in", "blurred" not in text and "focused" in text, text)
        except Exception as exc:
            rep.check("focus-out", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    else:
        text = drv.plain()
        rep.check("focus-stays-off", "blurred" not in text and "focused" in text, text)
    try:
        before = parse_ident(drv.plain())
        drv.resize()
        end = time.time() + 3
        after = before
        last = ""
        while time.time() < end:
            last = drv.plain()
            after = parse_ident(last)
            if before and after and (after["w"], after["h"]) != (before["w"], before["h"]):
                break
            time.sleep(0.15)
        ok = before and after and (after["w"], after["h"]) != (before["w"], before["h"])
        rep.check("resize", bool(ok), last)
    except Exception as exc:
        rep.check("resize", False, drv.launch_error(exc))
    drv.close()


def test_bytes(drv, rep, expect):
    try:
        data = bytes_of(drv, str(BINS / "showcase"), 1)
    except Exception as exc:
        rep.check("showcase-bytes", False, drv.launch_error(exc))
        drv.close()
        return
    text = data.decode("latin1", "replace")
    rep.check("alt-screen-bytes", "\x1b[?1049h" in text and "\x1b[?1049l" in text, _snip(text))
    if expect.get("paste", True):
        rep.check("paste-mode-bytes", "\x1b[?2004h" in text, _snip(text))
    else:
        rep.check("paste-mode-bytes", "\x1b[?2004h" not in text, _snip(text))
    if expect.get("mouse", drv.mouse):
        rep.check("mouse-opt-in-bytes", "\x1b[?1002h" in text and "\x1b[?1006h" in text, _snip(text))
    else:
        rep.check(
            "mouse-opt-in-bytes",
            "\x1b[?1002h" not in text and "\x1b[?1006h" not in text,
            _snip(text),
        )
    if expect.get("focus", drv.focus):
        rep.check("focus-mode-bytes", "\x1b[?1004h" in text, _snip(text))
    else:
        rep.check("focus-mode-bytes", "\x1b[?1004h" not in text, _snip(text))
    rep.check("attr-bold-cyan", "\x1b[0;1;36m" in text or "\x1b[1;36m" in text, _snip(text))
    if expect.get("underline_styles", True) and expect.get("name") != "screen":
        # tmux/screen base rows do not enable styled underlines. xterm does,
        # even at 256 colors. The name is filled in after profile detection
        # for xterm; unknown names keep the driver's flag.
        styled = expect.get("underline_styles")
    else:
        styled = expect.get("underline_styles", False)
    if drv.name in ("tmux", "screen"):
        styled = False
    if styled:
        ok = "\x1b[0;21m" in text and "\x1b[0;4:3m" in text and "\x1b[0;4m" in text
        rep.check("attr-underline", ok, _snip(text))
    else:
        # Match the CSI, not the digits. A typescript timestamp such as
        # 04:32 contains the substring "4:3".
        ok = (
            "\x1b[0;4m" in text
            and "\x1b[0;21m" not in text
            and "\x1b[0;4:3m" not in text
            and "\x1b[4:3m" not in text
        )
        rep.check("attr-underline", ok, _snip(text))
    rgb = expect.get("rgb")
    if drv.name == "xterm":
        # Filled from the profile the interactive showcase reported.
        rgb = expect.get("rgb")
    if rgb:
        rep.check("color-rgb-bytes", rgb in text, _snip(text))
    else:
        rep.check(
            "color-rgb-bytes",
            "38:2:80:200:120" not in text and "38;2;80;200;120" not in text and "38:2::80:200:120" not in text,
            _snip(text),
        )
    if expect.get("sync"):
        rep.check("sync-bytes", "\x1b[?2026h" in text, _snip(text))
    else:
        rep.check("sync-bytes", "\x1b[?2026h" not in text, _snip(text))
    try:
        hello = bytes_of(drv, str(BINS / "hello"), 1)
    except Exception as exc:
        rep.check("mouse-opt-out-bytes", False, drv.launch_error(exc))
        return
    htext = hello.decode("latin1", "replace")
    opt_out = "\x1b[?1002h" not in htext and "\x1b[?1006h" not in htext and "\x1b[?1049h" in htext
    rep.check("mouse-opt-out-bytes", opt_out, _snip(htext))


def _is_blue(rgb):
    r, g, b = rgb
    # Emulator ANSI blue is a theme color, not (0,0,255). A blue-dominant
    # sample still means the primary screen's blue fill is showing.
    return b > 70 and b > r + 10 and b > g


def test_alt(drv, rep):
    relay = isinstance(drv, RelayTerm)
    try:
        drv.start(["bash", str(PRELUDE), str(drv.art / "tty"), str(BINS / "hello")])
        text = drv.wait_text("daifuku", 6)
    except Exception as exc:
        rep.check("alt-screen-hides-primary", False, drv.launch_error(exc))
        drv.close()
        return
    if not relay:
        hidden = "daifuku" in text and "PRIMARY_MARKER" not in text
        rep.check("alt-screen-hides-primary", hidden, text)
    elif "daifuku" not in text:
        rep.check("alt-screen-hides-primary", False, text)
    if drv.pixels:
        try:
            rgb = drv.sample()
            rep.check("alt-screen-hides-primary" if relay else "alt-screen-pixel", not _is_blue(rgb), f"rgb=({rgb[0]:.0f},{rgb[1]:.0f},{rgb[2]:.0f})")
        except Exception as exc:
            rep.check("alt-screen-pixel", False, drv.launch_error(exc))
    try:
        drv.key("q")
    except Exception as exc:
        rep.check("alt-screen-restores", False, drv.launch_error(exc))
        drv.close()
        return
    if not relay:
        restored = drv.wait_text("PRIMARY_MARKER", 4)
        rep.check("alt-screen-restores", "PRIMARY_MARKER" in restored, restored)
    if drv.pixels:
        time.sleep(0.3)
        try:
            rgb = drv.sample()
            rep.check("alt-screen-restores" if relay else "alt-screen-restore-pixel", _is_blue(rgb), f"rgb=({rgb[0]:.0f},{rgb[1]:.0f},{rgb[2]:.0f})")
        except Exception as exc:
            rep.check("alt-screen-restores", False, drv.launch_error(exc))
    drv.close()


def test_examples(drv, rep):
    # hello echoes a key.
    try:
        drv.start([str(BINS / "hello")])
        text = drv.wait_text("daifuku", 5)
        drv.key("z")
        text = drv.wait_text("key: z", 3)
        rep.check("hello-key", "key: z" in text, text)
        drv.key("q")
    except Exception as exc:
        rep.check("hello-key", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    drv.close()

    try:
        drv.start([str(BINS / "keys")])
        drv.wait_text("keys", 5)
        drv.key("z")
        text = drv.wait_text("z", 3)
        lines = [ln.strip() for ln in text.splitlines()]
        rep.check("keys-example", "z" in lines, text)
        drv.key("q")
    except Exception as exc:
        rep.check("keys-example", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    drv.close()

    try:
        drv.start([str(BINS / "unicode")])
        text = drv.wait_text("日本語", 5)
        family = "👨‍👩‍👧" in text or ("👨" in text and "👩" in text and "👧" in text)
        ok = all(s in text for s in ("日本語", "😀", "café")) and family
        # The numbers daifuku prints for those samples.
        ok = ok and "6" in text and "2" in text
        rep.check("unicode-example", ok, text)
        drv.key("q")
    except Exception as exc:
        rep.check("unicode-example", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    drv.close()

    try:
        drv.start([str(BINS / "demo")])
        text = drv.wait_text("daifuku", 5)
        drv.key("4")
        text = drv.wait_text("width 6", 3)
        ok = "width 6" in text and "width 2" in text and "width 1" in text and "日本語" in text
        rep.check("demo-unicode-page", ok, text)
        drv.key("q")
    except Exception as exc:
        rep.check("demo-unicode-page", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    drv.close()

    try:
        drv.start([str(BINS / "split")])
        text = drv.wait_text("left", 5)
        before = "left" in text and "right" in text
        drv.resize()
        text = ""
        end = time.time() + 3
        while time.time() < end:
            text = drv.plain()
            if "left" in text and "right" in text:
                break
            time.sleep(0.15)
        rep.check("split-example", before and "left" in text and "right" in text, text)
        drv.key("q")
    except Exception as exc:
        rep.check("split-example", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    drv.close()

    if not drv.mouse:
        try:
            drv.start([str(BINS / "paint")])
            text = drv.wait_text("paint", 5)
            rep.check("paint-without-mouse", "paint" in text and "●" not in text, text)
            drv.key("q")
        except Exception as exc:
            rep.check("paint-without-mouse", False, drv.launch_error(exc))
        drv.close()
        return
    try:
        drv.start([str(BINS / "paint")])
        drv.wait_text("paint", 5)
        drv.click()
        text = drv.wait_text("●", 3)
        rep.check("paint-mouse", "●" in text, text)
        drv.key("q")
    except Exception as exc:
        rep.check("paint-mouse", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    drv.close()


def test_color_visible(drv, rep):
    try:
        drv.start([str(PROBE), "fill"])
        time.sleep(0.6)
        if drv.pixels:
            r, g, b = drv.sample()
            ok = r > 140 and r > g * 2 and r > b * 2
            rep.check("color-visible", ok, f"rgb=({r:.0f},{g:.0f},{b:.0f})")
        elif getattr(drv, "ansi_color", False):
            ansi = drv.ansi()
            ok = "41" in ansi or "48;2" in ansi or "48:2" in ansi or "101" in ansi or "31" in ansi
            rep.check("color-visible", ok, ansi[:1500])
        else:
            # GNU screen's hardcopy has no SGR. The bytes check is the color
            # evidence; here we only require the fill glyphs to be on screen.
            text = drv.plain()
            rep.check("color-glyphs", text.count("#") > 30, text[:800])
        drv.key("q")
    except Exception as exc:
        rep.check("color-visible", False, drv.launch_error(exc) + "\n" + _safe_plain(drv))
    drv.close()


def _snip(text):
    text = text.replace("\x1b", "ESC")
    if len(text) > 1800:
        return text[:900] + " … " + text[-700:]
    return text


def _safe_plain(drv):
    try:
        return drv.plain()
    except Exception as exc:
        return f"(capture failed: {exc})"


EXPECT = {
    "tmux": {
        "name": "tmux",
        "colors": "8 colors",
        "mouse": True,
        "focus": True,
        "rgb": None,
        "underline_styles": False,
        "sync": False,
    },
    "screen": {
        "name": "screen",
        "colors": "8 colors",
        "mouse": False,
        "focus": False,
        "rgb": None,
        "underline_styles": False,
        "sync": False,
        "paste": False,
    },
    "xterm": {
        "name_in": ("xterm", "xterm-direct"),
        "mouse": True,
        "focus": True,
        "underline_styles": True,
        "sync": False,
        "rgb": None,
    },
    "kitty": {
        "name": "kitty",
        "colors": "truecolor",
        "mouse": True,
        "focus": True,
        "rgb": "38:2:80:200:120",
        "underline_styles": True,
        "sync": True,
    },
    "alacritty": {
        "name": "alacritty",
        "colors": "truecolor",
        "mouse": True,
        "focus": True,
        "rgb": "38;2;80;200;120",
        "underline_styles": True,
        "sync": True,
    },
    "wezterm": {
        "name": "wezterm",
        "colors": "truecolor",
        "mouse": True,
        "focus": True,
        "rgb": "38:2::80:200:120",
        "underline_styles": True,
        "sync": True,
    },
    "foot": {
        "name": "foot",
        "colors": "truecolor",
        "mouse": True,
        "focus": True,
        "rgb": "38:2::80:200:120",
        "underline_styles": True,
        "sync": True,
    },
}

DRIVERS = {
    "tmux": Tmux,
    "screen": Screen,
    "xterm": XTerm,
    "kitty": Kitty,
    "alacritty": Alacritty,
    "wezterm": Wez,
    "foot": Foot,
}


def apply_xterm_rgb(expect, rep):
    """Once profile detection has run, lock the RGB bytes to that row."""
    if "name" not in expect:
        for check in rep.checks:
            if check["name"] == "profile" and check["pass"]:
                if "xterm-direct" in check["detail"]:
                    expect["rgb"] = "38:2::80:200:120"
                    expect["colors"] = "truecolor"
                else:
                    expect["rgb"] = None
                    expect["colors"] = "256 colors"
    return expect


def run_one(kind):
    cls = DRIVERS[kind]
    drv = cls()
    rep = Report(kind, drv.version)
    expect = dict(EXPECT[kind])
    print(f"\n== {kind} ({drv.version}) ==", flush=True)
    try:
        test_width(drv, rep)
        test_showcase(drv, rep, expect)
        expect = apply_xterm_rgb(expect, rep)
        test_bytes(drv, rep, expect)
        test_alt(drv, rep)
        test_color_visible(drv, rep)
        test_examples(drv, rep)
    finally:
        drv.close()
    return rep


def count_pixels(path):
    """Count near-red and near-blue pixels in a screenshot."""
    result = subprocess.run(
        ["convert", str(path), "-depth", "8", "rgb:-"],
        capture_output=True,
        timeout=20,
    )
    raw = result.stdout
    red = blue = 0
    for i in range(0, len(raw) - 2, 3):
        r, g, b = raw[i], raw[i + 1], raw[i + 2]
        if r > 180 and g < 70 and b < 70:
            red += 1
        if b > 180 and r < 70 and g < 70:
            blue += 1
    return red, blue


def grab_window(window, dest):
    env = child_env()
    try:
        result = subprocess.run(
            ["import", "-window", str(window), str(dest)],
            env=env,
            capture_output=True,
            timeout=5,
        )
    except subprocess.TimeoutExpired:
        return False
    return result.returncode == 0 and Path(dest).exists() and Path(dest).stat().st_size > 32


def candidate_windows(wid):
    ids = []
    if wid:
        ids.append(str(wid))
    for args in (["--class", "weston"], ["--name", "weston"], ["--name", "daifuku-matrix"]):
        found = run(["xdotool", "search", *args])
        for item in found.stdout.split():
            if item not in ids:
                ids.append(item)
    ids.append("root")
    return ids


def shot_best(wid, dest):
    """Grab the window that contains the most red. Weston has more than one
    X window, and import can hang on a stale id.
    """
    best = None
    best_red = -1
    tmp = Path(str(dest) + ".try.png")
    for window in candidate_windows(wid):
        if not grab_window(window, tmp):
            continue
        red, _blue = count_pixels(tmp)
        if red > best_red:
            best_red = red
            tmp.replace(dest)
            best = window
        elif tmp.exists():
            tmp.unlink()
    return best is not None


def judge_graphics(report, red, blue):
    """image: a placed picture is a red rectangle. fallback: half blocks are red and blue."""
    graphics = (report or {}).get("graphics", "")
    if graphics and graphics != "none":
        ok = red >= 800 and blue < 400
        detail = f"image red={red} blue={blue}"
        return ok, detail
    ok = red >= 150 and blue >= 150
    detail = f"fallback red={red} blue={blue}"
    return ok, detail


def run_graphics():
    """Place a picture and screenshot kitty, wezterm, foot, sixel xterm,
    alacritty, screen, and kitty-under-tmux with passthrough on and off.
    """
    ensure_display()
    OUT.mkdir(parents=True, exist_ok=True)
    probe = str(PROBE)
    if not os.path.isfile(probe):
        built = subprocess.run(
            ["go", "build", "-o", probe, "./tools/terminal-matrix"],
            cwd=ROOT,
            capture_output=True,
            text=True,
            timeout=120,
            env=child_env(),
        )
        if built.returncode != 0:
            print(built.stderr)
            return 1
    records = []

    def finish(kind, version, report, wid):
        png = OUT / f"graphics-{kind}.png"
        shot = shot_best(wid, png)
        red = blue = 0
        if shot:
            red, blue = count_pixels(png)
            art = Path("/opt/cursor/artifacts")
            art.mkdir(parents=True, exist_ok=True)
            (art / png.name).write_bytes(png.read_bytes())
        pixels_ok, detail = judge_graphics(report, red, blue) if report else (False, "no report")
        want = {
            "kitty": "kitty",
            "wezterm": "kitty",
            "foot": "sixel",
            "xterm": "sixel",
            "alacritty": "none",
            "screen": "none",
            "tmux-on": "kitty",
            "tmux-off": "none",
        }.get(kind)
        detected = (report or {}).get("graphics")
        proto_ok = detected == want
        if kind == "tmux-on" and report:
            proto_ok = proto_ok and report.get("passthrough") and report.get("placeholders")
        rec = {
            "name": kind,
            "installed": True,
            "version": version,
            "report": report,
            "screenshot": str(png) if shot else "",
            "red": red,
            "blue": blue,
            "pixels": detail,
            "protocol_ok": proto_ok,
            "pixels_ok": pixels_ok,
            "pass": bool(proto_ok and pixels_ok and report),
        }
        if report is None:
            rec["error"] = "probe did not write a report"
            rec["pass"] = False
        records.append(rec)
        print(
            f"{kind}: {'PASS' if rec['pass'] else 'FAIL'} protocol={detected} {detail}",
            flush=True,
        )

    def via_driver(kind, version_cmd, prep=None):
        if shutil.which(version_cmd[0]) is None:
            records.append({"name": kind, "installed": False, "pass": False})
            print(f"{kind}: not installed")
            return
        out = OUT / f"graphics-{kind}.json"
        out.unlink(missing_ok=True)
        ver = run(version_cmd, timeout=10)
        version = (ver.stdout or ver.stderr).strip().splitlines()
        version = version[0] if version else ""
        cls = DRIVERS[kind if kind != "screen" else "xterm"]
        drv = cls()
        if prep:
            prep(drv)
        print(f"graphics {kind} ({version})", flush=True)
        report = None
        wid = None
        try:
            if kind == "screen":
                launch_screen(drv, probe, out)
            else:
                drv.start([probe, "graphics", str(out)])
            deadline = time.time() + 12
            while time.time() < deadline and not out.exists():
                time.sleep(0.05)
            time.sleep(0.4)
            wid = getattr(drv, "wid", None)
            if out.exists():
                report = json.loads(out.read_text())
            finish(kind, version, report, wid)
        except Exception as exc:
            records.append({"name": kind, "installed": True, "version": version, "error": str(exc), "pass": False})
            print(f"{kind}: FAIL {exc}", flush=True)
        finally:
            drv.close()

    def launch_screen(drv, probe_bin, out):
        # Screen has no pixel protocol. Run it inside xterm so the half-block
        # fallback is actually painted, and do not ask xterm for vt340: the
        # inner TERM is screen either way.
        drv.xterm_extra = ()
        rc = drv.art / "screenrc"
        rc.write_text("startup_message off\n")
        drv.start(["screen", "-U", "-c", str(rc), probe_bin, "graphics", str(out)])

    via_driver("kitty", ["kitty", "--version"])
    via_driver("wezterm", ["wezterm", "--version"])
    via_driver("foot", ["foot", "--version"])
    via_driver("xterm", ["xterm", "-version"], prep=lambda drv: setattr(drv, "xterm_extra", ("-ti", "vt340")))
    via_driver("alacritty", ["alacritty", "--version"])
    via_driver("screen", ["screen", "--version"])
    run_tmux_graphics(probe, True, records, finish)
    run_tmux_graphics(probe, False, records, finish)
    summary = OUT / "graphics.json"
    summary.write_text(json.dumps(records, indent=2) + "\n")
    print(summary)
    return 0 if records and all(r.get("pass") for r in records) else 1


def run_tmux_graphics(probe, passthrough, records, finish):
    """Kitty as the outer terminal, tmux 3.4 inside, passthrough on or off."""
    kind = "tmux-on" if passthrough else "tmux-off"
    if shutil.which("kitty") is None or not Path("/usr/bin/tmux").exists():
        records.append({"name": kind, "installed": False, "pass": False})
        print(f"{kind}: not installed")
        return
    out = OUT / f"graphics-{kind}.json"
    out.unlink(missing_ok=True)
    conf = HOME / f"{kind}.conf"
    lines = [
        "set -g default-terminal tmux-256color",
        "set -g status off",
        "set -g escape-time 10",
        "set -g focus-events on",
        "set -as terminal-overrides ',*:RGB'",
        "set -g allow-passthrough " + ("on" if passthrough else "off"),
        "",
    ]
    conf.write_text("\n".join(lines))
    env = child_env()
    proc = subprocess.Popen(
        [
            "kitty",
            "--config",
            "NONE",
            "-o",
            "font_family=DejaVu Sans Mono",
            "-o",
            "font_size=12",
            "-o",
            "confirm_os_window_close=0",
            "-o",
            "enable_audio_bell=no",
            "-o",
            "background=#000000",
            "-T",
            kind,
            "-e",
            "/usr/bin/tmux",
            "-L",
            kind,
            "-f",
            str(conf),
            "new-session",
            probe,
            "graphics",
            str(out),
        ],
        env=env,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    print(f"graphics {kind}", flush=True)
    report = None
    wid = None
    try:
        deadline = time.time() + 12
        while time.time() < deadline and not out.exists():
            if proc.poll() is not None:
                break
            time.sleep(0.05)
        time.sleep(0.5)
        found = run(["xdotool", "search", "--name", kind])
        ids = found.stdout.split()
        wid = ids[-1] if ids else None
        if out.exists():
            report = json.loads(out.read_text())
        ver = run(["/usr/bin/tmux", "-V"]).stdout.strip()
        finish(kind, ver + " outer kitty 0.32.2", report, wid)
    except Exception as exc:
        records.append({"name": kind, "installed": True, "error": str(exc), "pass": False})
        print(f"{kind}: FAIL {exc}", flush=True)
    finally:
        if proc.poll() is None:
            proc.kill()
        subprocess.run(["/usr/bin/tmux", "-L", kind, "kill-server"], capture_output=True)


def main():
    if len(sys.argv) > 1 and sys.argv[1] == "graphics":
        sys.exit(run_graphics())
    only = None
    if len(sys.argv) > 1:
        only = sys.argv[1].split(",")
    ensure_display()
    OUT.mkdir(parents=True, exist_ok=True)
    reports = []
    kinds = only or list(DRIVERS)
    for kind in kinds:
        try:
            reports.append(run_one(kind))
        except Exception as exc:
            rep = Report(kind, "")
            rep.check("harness", False, f"{type(exc).__name__}: {exc}")
            reports.append(rep)
    commit = run(["git", "-C", str(ROOT), "rev-parse", "HEAD"]).stdout.strip()
    go_ver = run(["/usr/local/go/bin/go", "version"]).stdout.strip()
    summary = {
        "commit": commit,
        "go": go_ver,
        "terminals": [
            {
                "name": rep.name,
                "version": rep.version,
                "pass": rep.ok,
                "checks": rep.checks,
            }
            for rep in reports
        ],
        "not_covered": [
            {
                "name": "Apple Terminal",
                "why": "macOS Terminal.app cannot run on this Linux cloud VM.",
            },
            {
                "name": "iTerm2",
                "why": "iTerm2 is a macOS application and cannot run on this Linux cloud VM.",
            },
            {
                "name": "Windows Terminal",
                "why": "Windows Terminal cannot run on this Linux cloud VM.",
            },
            {
                "name": "conhost",
                "why": "The Windows console host cannot run on this Linux cloud VM.",
            },
        ],
    }
    path = OUT / "report.json"
    path.write_text(json.dumps(summary, indent=2, ensure_ascii=False) + "\n")
    print("\n== summary ==", flush=True)
    for rep in reports:
        failed = [c["name"] for c in rep.checks if not c["pass"]]
        print(f"{rep.name}: {'PASS' if rep.ok else 'FAIL'} {failed}", flush=True)
    print(f"wrote {path}", flush=True)
    return 0 if all(rep.ok for rep in reports) else 1


if __name__ == "__main__":
    sys.exit(main())
