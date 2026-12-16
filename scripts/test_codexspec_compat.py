"""Offline tests for the two repository-specific CodexSpec compatibility changes."""
import errno
import os
import runpy
import subprocess
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / ".codexspec/scripts"


class Compatibility(unittest.TestCase):
    def test_literal_names(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            script = (SCRIPTS / "review-context.sh").read_text()
            probe = script[script.index("is_binary_file() {"):script.index("classify_inventory() {")]
            probe += '\nemit_error() { exit 2; }\nif is_binary_file "$1"; then echo binary; else echo text; fi'
            for name in ("-", "--version", "-file"):
                (directory / name).write_text("nonempty\n")
                result = subprocess.run(["bash", "-c", probe, "test", name], cwd=tmp,
                                        input=b"", capture_output=True, timeout=15)
                self.assertEqual((result.returncode, result.stdout), (0, b"text\n"))

    @unittest.skipIf(os.name == "nt", "Windows uses exclusive rename")
    def test_exclusive_creation_on_filesystems_without_links(self):
        source = SCRIPTS / "commit-staged-helper.py"
        self.assertEqual(source.read_bytes(), (ROOT / ".claude/commands/codexspec/commit-staged-helper.py").read_bytes())
        helper = runpy.run_path(str(source))
        acquire = helper["_distill_locked_index"]
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp).resolve()
            index = directory / "index"
            index.write_bytes(b"original")
            lock = directory / "index.lock"
            git = SimpleNamespace(run=lambda *args: SimpleNamespace(stdout=str(index)))
            with mock.patch.object(os, "link", side_effect=OSError(errno.ENOTSUP, "links unavailable")), \
                    mock.patch.dict(acquire.__wrapped__.__globals__, {"_distill_entries": lambda *args: {"other": "same"}}):
                with acquire(directory, git, {"owned"}) as state:
                    self.assertTrue(lock.exists())
                    state["index"].write_bytes(b"updated")
                    state["publish"] = True
                self.assertEqual(index.read_bytes(), b"updated")
                self.assertFalse(lock.exists())
                with self.assertRaises(RuntimeError):
                    with acquire(directory, git, set()):
                        raise RuntimeError("stop before publication")
                self.assertFalse(lock.exists())
                original_stat = os.fstat
                injected = []

                def fault(fd):
                    if not injected and lock.exists() and os.path.samestat(os.stat(fd), lock.stat()):
                        injected.append(True)
                        raise OSError(errno.EIO, "synthetic lock initialization fault")
                    return original_stat(fd)

                with mock.patch.object(os, "fstat", fault), self.assertRaises(OSError):
                    with acquire(directory, git, set()):
                        self.fail("initialized after failed fstat")
                self.assertTrue(injected)
                self.assertFalse(lock.exists())
                saved_fdopen = os.fdopen

                class FailingClose:
                    def __init__(self, fd, mode):
                        self.stream = saved_fdopen(fd, mode)

                    def __enter__(self):
                        return self.stream

                    def __exit__(self, *args):
                        self.stream.close()
                        raise OSError(errno.EIO, "synthetic close failure")

                with mock.patch.object(os, "fdopen", FailingClose), self.assertRaises(OSError):
                    with acquire(directory, git, set()) as state:
                        state["index"].write_bytes(b"rejected")
                        state["publish"] = True
                self.assertFalse(lock.exists())
                self.assertEqual(index.read_bytes(), b"updated")

                saved_open = Path.open
                failed = []

                def interrupted(path, *args, **kwargs):
                    if path == lock and not failed and index.read_bytes() == b"published":
                        failed.append(True)
                        raise OSError(errno.EIO, "transient ownership read error")
                    return saved_open(path, *args, **kwargs)

                with mock.patch.object(Path, "open", interrupted):
                    with acquire(directory, git, set()) as state:
                        state["index"].write_bytes(b"published")
                        state["publish"] = True
                self.assertTrue(failed)
                self.assertFalse(lock.exists())
                lock.write_bytes(b"other writer")
                with self.assertRaises(helper["AutomationError"]):
                    with acquire(directory, git, set()):
                        self.fail("replaced competing lock")
                self.assertEqual(lock.read_bytes(), b"other writer")


if __name__ == "__main__":
    unittest.main()
