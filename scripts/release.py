"""Build cross-platform release archives from the current checkout."""
import hashlib
import os
from pathlib import Path
import subprocess
import tarfile
import tempfile
import zipfile


def main():
    version = os.environ.get("VERSION", "dev")
    if not version or any(c not in "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-_" for c in version):
        raise ValueError("invalid version")
    out = Path("dist")
    out.mkdir(exist_ok=True)
    archives = []
    with tempfile.TemporaryDirectory() as temp:
        for system in ("linux", "darwin", "windows"):
            for arch in ("amd64", "arm64"):
                name = "contextkit.exe" if system == "windows" else "contextkit"
                binary = Path(temp) / name
                env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0",
                           GOMODCACHE=str(Path(temp) / "module-cache"))
                subprocess.run(
                    ["go", "build", "-trimpath", "-ldflags",
                     f"-s -w -X github.com/AdemGhalleb/ContextKit/internal/cli.Version={version}",
                     "-o", str(binary), "./cmd/contextkit"],
                    env=env, check=True,
                )
                stem = f"contextkit_{version}_{system}_{arch}"
                if system == "windows":
                    archive = out / (stem + ".zip")
                    with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as z:
                        z.write(binary, name)
                        z.write("LICENSE", "LICENSE")
                else:
                    archive = out / (stem + ".tar.gz")
                    with tarfile.open(archive, "w:gz") as t:
                        t.add(binary, arcname=name)
                        t.add("LICENSE", arcname="LICENSE")
                archives.append(archive)
    with (out / "checksums.txt").open("w", encoding="utf-8") as f:
        for archive in sorted(archives):
            digest = hashlib.sha256(archive.read_bytes()).hexdigest()
            f.write(f"{digest}  {archive.name}\n")


if __name__ == "__main__":
    main()
