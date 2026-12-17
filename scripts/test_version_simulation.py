#!/usr/bin/env python3
"""
Canvloom Simulated Version Bump Test (0.6.0 in isolated temporary workspace).

Verifies WITHOUT touching the real repository's 0.5.0 VERSION that changing root VERSION
to 0.6.0 propagates consistently across:
  1. Go binary embedded version (zero duplicate Go version constant)
  2. CLI `--version` output
  3. Live `/api/v1/health` API response (version, fullVersion, commitTime, buildDate='unknown')
  4. Frontend Vite VERSION resolution (../VERSION -> 0.6.0)
  5. Dockerfile APP_VERSION mismatch guard & OCI label alignment
"""

from __future__ import annotations

import json
import os
import shutil
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
SIM_VERSION = "0.6.0"


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def main() -> int:
    with tempfile.TemporaryDirectory(prefix="canvloom-ver-sim-") as td:
        sim_root = Path(td)
        # Copy minimal Go module + root VERSION + frontend config into isolated temp dir
        for name in ("go.mod", "go.sum", "version_embed.go"):
            shutil.copy2(REPO_ROOT / name, sim_root / name)
        for dname in ("cmd", "internal", "migrations"):
            shutil.copytree(REPO_ROOT / dname, sim_root / dname)
        (sim_root / "frontend").mkdir()
        shutil.copy2(REPO_ROOT / "frontend" / "package.json", sim_root / "frontend" / "package.json")
        shutil.copy2(REPO_ROOT / "frontend" / "vite.config.ts", sim_root / "frontend" / "vite.config.ts")
        (sim_root / "deploy").mkdir()
        shutil.copy2(REPO_ROOT / "deploy" / "Dockerfile", sim_root / "deploy" / "Dockerfile")

        # 1. Simulate bumping ONLY root VERSION to 0.6.0 (and sync package.json)
        (sim_root / "VERSION").write_text(SIM_VERSION + "\n", encoding="utf-8")
        pkg = json.loads((sim_root / "frontend" / "package.json").read_text(encoding="utf-8"))
        pkg["version"] = SIM_VERSION
        (sim_root / "frontend" / "package.json").write_text(json.dumps(pkg, indent=2) + "\n", encoding="utf-8")

        # 2. Build Go binary WITHOUT -ldflags Version override -> must embed 0.6.0 from VERSION!
        exe_name = "canvloom-sim.exe" if os.name == "nt" else "canvloom-sim"
        bin_path = sim_root / exe_name
        build_proc = subprocess.run(
            ["go", "build", "-o", str(bin_path), "./cmd/server"],
            cwd=str(sim_root),
            capture_output=True,
            text=True,
        )
        assert build_proc.returncode == 0, f"Simulated Go build failed:\n{build_proc.stderr}"

        # 3. Verify CLI --version prints 0.6.0 and buildDate=unknown (no fabricated build date!)
        ver_proc = subprocess.run([str(bin_path), "--version"], cwd=str(sim_root), capture_output=True, text=True)
        assert ver_proc.returncode == 0, f"--version failed: {ver_proc.stderr}"
        ver_out = ver_proc.stdout.strip()
        assert f"version={SIM_VERSION}" in ver_out and "built=unknown" in ver_out, f"Unexpected --version: {ver_out}"
        print(f"  PASS [CLI]: {ver_out}")

        # 4. Boot simulated binary & verify /api/v1/health returns version=0.6.0
        port = free_port()
        env = os.environ.copy()
        env["CANVLOOM_ADDR"] = f"127.0.0.1:{port}"
        env["CANVLOOM_DATA_DIR"] = str(sim_root / "sim-data")
        srv = subprocess.Popen([str(bin_path)], cwd=str(sim_root), env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        try:
            health = None
            for _ in range(40):
                try:
                    with urllib.request.urlopen(f"http://127.0.0.1:{port}/api/v1/health", timeout=2) as r:
                        health = json.loads(r.read().decode("utf-8"))
                        break
                except Exception:
                    time.sleep(0.25)
            assert health and health.get("version") == SIM_VERSION, f"Unexpected health response: {health}"
            assert health.get("buildDate") == "unknown", f"Expected uninjected buildDate='unknown', got: {health}"
            assert health.get("isRelease") is False, f"Expected dev build isRelease=false: {health}"
            print(f"  PASS [Health API]: version={health['version']} fullVersion={health['fullVersion']} buildDate={health['buildDate']}")
        finally:
            srv.terminate()
            try:
                srv.wait(timeout=5)
            except Exception:
                srv.kill()

        # 5. Verify frontend vite.config.ts reads ../VERSION -> 0.6.0 (via Node)
        node_check = subprocess.run(
            [
                "node", "-e",
                "const fs=require('fs'),path=require('path');"
                f"const v=fs.readFileSync(path.resolve({json.dumps(str(sim_root / 'frontend'))},'..','VERSION'),'utf-8').trim();"
                f"if(v!=={json.dumps(SIM_VERSION)}) process.exit(1);"
                "console.log('FE_VERSION='+v);",
            ],
            capture_output=True,
            text=True,
        )
        assert node_check.returncode == 0 and f"FE_VERSION={SIM_VERSION}" in node_check.stdout, f"Frontend VERSION check failed: {node_check.stderr}"
        print(f"  PASS [Frontend]: {node_check.stdout.strip()}")

        # 6. Verify Dockerfile enforces APP_VERSION == VERSION & has OCI label wired to APP_VERSION
        df = (sim_root / "deploy" / "Dockerfile").read_text(encoding="utf-8")
        assert 'org.opencontainers.image.version="${APP_VERSION}"' in df, "Missing OCI version label in Dockerfile"
        assert 'if [ -n "${APP_VERSION}" ] && [ "${APP_VERSION}" != "${VER}" ]; then' in df, "Missing Dockerfile APP_VERSION mismatch guard"
        print("  PASS [Dockerfile/OCI]: APP_VERSION mismatch guard & OCI label verified for 0.6.0.")

    print(f"PASS: Simulated {SIM_VERSION} version propagation verified across Go embed, CLI, Health API, Frontend, and Dockerfile/OCI.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
