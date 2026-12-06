import subprocess

from pathlib import Path


def run_tests() -> tuple[bool, str]:
    result = subprocess.run(
        [
            "docker",
            "run",
            "--rm",
            "--network",
            "none",
            "--memory",
            "256m",
            "--cpus",
            "1",
            "-pids-limit",
            "64",
            "--cap-drop",
            "ALL",
            "--security-opt",
            "no-new-privileges",
            "-v",
            f"{Path('workspace').resolve()}:/app:ro",
            "-w",
            "/app",
            "agent-test-runner",
            "python",
            "-m",
            "pytest",
            "-p",
            "no:cacheprovider",
            "-q",
        ],
        capture_output=True,
        text=True,
        timeout=30,
    )

    return (result.returncode == 0, result.stdout + result.stderr)
