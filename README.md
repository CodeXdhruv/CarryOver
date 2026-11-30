# CarryOver

CarryOver is a **Linux OS migration & cloud/USB backup** tool built on top of [restic](https://restic.net) and [rclone](https://rclone.org).  It provides both a powerful CLI and a friendly GTK GUI for creating encrypted backups and restoring them on a different machine.

---

## Table of Contents

1. [Installation](#installation)
2. [Configuration](#configuration)
3. [CLI Usage](#cli-usage)
4. [GUI Usage](#gui-usage)
5. [Google Drive / Cloud Backups](#google‑drive‑cloud-backups)
6. [Local / USB Backups](#local‑usb-backups)
7. [Restoring a Backup](#restoring-a-backup)
8. [Common Commands Cheat‑Sheet](#common-commands-cheat‑sheet)
9. [Troubleshooting](#troubleshooting)
10. [Contributing & License](#contributing--license)

---

## Installation

```bash
# Install dependencies (go, restic, rclone, xclip/wl-clipboard for clipboard support)
sudo apt-get update && sudo apt-get install -y git make wget curl gnupg

# Install Go (latest)
curl -fsSL https://go.dev/dl/$(curl -fsSL https://go.dev/VERSION?m=text).linux-amd64.tar.gz \
    | sudo tar -C /usr/local -xzvf -
export PATH=$PATH:/usr/local/go/bin

# Clone the repository
git clone git@github.com:CodeXdhruv/CarryOver.git ~/CarryOver
cd ~/CarryOver

# Build and install the .deb package (requires sudo)
make package
sudo dpkg -i dist/carryover_1.3.0_amd64.deb
```

The `make package` target builds the Go binary, copies the GUI, and creates a `.deb` containing both.

---

## Configuration

### Git (optional – for contributing)
```bash
# Set your identity (already done for this repo)
git config --global user.name "codexdhruv"
git config --global user.email "dhruvsen24@gmail.com"
```

### rclone – Google Drive remote
1. **Create a remote named `gdrive`** (the GUI will also trigger this step if the remote does not exist):
   ```bash
   rclone config create gdrive drive
   ```
   This opens your default browser, asks you to log in with a Google account, and stores the OAuth token in `~/.config/rclone/rclone.conf`.
2. **Verify the remote:**
   ```bash
   rclone lsd gdrive:
   ```
   You should see the list of top‑level folders on your Drive.
3. **Create the backup folder:**
   ```bash
   rclone mkdir gdrive:carryover-backup
   ```

---

## CLI Usage

CarryOver mirrors the `restic` command‑line interface but adds convenient flags.

### Backup
```bash
carryover backup \
    --home /path/to/your/home          # source directory (default: $HOME)
    --dest /path/to/backup/repo         # local path, USB mount, or rclone:<remote>:<folder>
    --password "your‑passphrase"        # encryption passphrase (or set RESTIC_PASSWORD env var)
    [--dry-run]                         # simulate without writing data
```
**Examples:**
- Local folder: `carryover backup --home $HOME --dest /mnt/usb/backup --password "mySecret"`
- Google Drive: `carryover backup --home $HOME --dest rclone:gdrive:carryover-backup --password "mySecret"`

### Restore
```bash
carryover restore \
    --dest /path/to/backup/repo         # same destination used for backup
    [--snapshot <id|latest>]            # snapshot to restore (default: latest)
    [--home /new/home]                  # where to place the restored files
    --password "your‑passphrase"        # same passphrase used for backup
    [--plan-only]                       # dry‑run – show what would be restored
    [--yes]                             # skip interactive confirmation
```
**Example:**
```bash
RESTIC_PASSWORD="mySecret" carryover restore \
    --dest rclone:gdrive:carryover-backup \
    --snapshot latest \
    --home /tmp/restore-target \
    --yes
```

---

## GUI Usage

The modernized GTK4/Libadwaita GUI (`carryover-gui`) features a clean white sidebar, high-contrast forest green aesthetics, vector emblems, and dedicated workflow sections:

1. **Home Dashboard**
   - **System Readiness Card**: Instant glance at preflight status, core tool availability, and free disk space.
   - **Recent Snapshots Timeline**: Live history of previous workstation backup runs.
   - **Smart Search & Analyzer**: Interactive isometric scanner with real-time laser sweep animation and automated preflight folder discovery recommendations.

2. **Backup Pipeline**
   - **Destination Selector**: Choose *Local Folder / USB* or *Google Drive* via rclone integration.
   - **Directory Selection**: Browse and pick specific folders to bundle into encrypted restic repositories.
   - **Passphrase Encryption**: Military-grade client-side encryption.

3. **Restore Pipeline**
   - Select destination and browse available snapshot archives.
   - **Plan Only (Dry Run)**: Safely simulate extraction and package mapping before altering filesystem contents.
   - **Ansible Playbook Integration**: Automated idempotent configuration restoration.

4. **Package Mapper**
   - Cross-distribution package name translation engine assisting migrations between `apt`, `dnf`, `pacman`, and `zypper`.

5. **System Doctor (Preflight Diagnostics)**
   - Live dependency audit suite with real-time spinning progress indicators.
   - Verifies `restic` binary compatibility, privilege elevation (`pkexec`), disk headroom, SSH key directory permissions, and active package managers with clear status pills (`● PASSED` / `▲ WARN` / `✖ FAILED`).

6. **Settings**
   - Configure global storage targets, cloud remotes, and system environment defaults.

---

## Google Drive / Cloud Backups

- The GUI and CLI use the **`rclone:gdrive:<folder>`** URI scheme.
- `rclone` handles all API communication; CarryOver only passes the remote path to `restic`.
- **Important:** The first time you select Google Drive, you must complete the OAuth flow. After that the token is cached, and subsequent backups/restores are instantaneous.
- If you want to change the Google account, click **Re‑authenticate** in the GUI or run `rclone config delete gdrive` and repeat the `rclone config create gdrive drive` step.

---

## Local / USB Backups

Simply point `--dest` (CLI) or the Destination dropdown (GUI) to a mounted directory, e.g., `/mnt/usb/backup`. The backup repository is a regular `restic` repo and can be inspected with `restic -r /mnt/usb/backup snapshots`.

---

## Restoring a Backup

1. **Identify the snapshot** you want to restore:
   ```bash
   restic -r rclone:gdrive:carryover-backup snapshots
   ```
2. **Dry‑run** to see the plan:
   ```bash
   RESTIC_PASSWORD="mySecret" carryover restore \
       --dest rclone:gdrive:carryover-backup \
       --snapshot <snapshot‑id> \
       --plan-only
   ```
3. **Perform the restore** (replace `<snapshot‑id>` or use `latest`):
   ```bash
   RESTIC_PASSWORD="mySecret" carryover restore \
       --dest rclone:gdrive:carryover-backup \
       --snapshot latest \
       --home /new/home \
       --yes
   ```
   The files will appear under `/new/home` preserving the original directory tree.

---

## Common Commands Cheat‑Sheet

| Action | CLI | GUI |
|--------|-----|-----|
| **Create Google‑Drive remote** | `rclone config create gdrive drive` | *Backup → Google Drive → Authenticate & Connect* |
| **Create backup** | `carryover backup --home $HOME --dest rclone:gdrive:carryover-backup --password "myPass"` | *Backup tab → Destination → Google Drive → Run Backup Pipeline* |
| **List snapshots** | `restic -r rclone:gdrive:carryover-backup snapshots` | *Restore tab → Choose destination → List Snapshots* |
| **Dry‑run restore** | `RESTIC_PASSWORD="myPass" carryover restore --dest rclone:gdrive:carryover-backup --snapshot latest --plan-only` | *Restore tab → Destination → Show Plan* |
| **Full restore** | `RESTIC_PASSWORD="myPass" carryover restore --dest rclone:gdrive:carryover-backup --snapshot latest --yes` | *Restore tab → Destination → Run Restore Pipeline* |
| **Push changes to GitHub** | `git push origin main` | N/A |
| **Update repository** | `git pull && make package && sudo dpkg -i dist/carryover_*.deb` | N/A |

---

## Troubleshooting

| Symptom | Likely Cause | Fix |
|---------|--------------|-----|
| `Error: either --password, --password-file, or RESTIC_PASSWORD env var is required` | Passphrase not passed to `carryover backup` (old GUI bug). | The GUI now sets `RESTIC_PASSWORD` in the subprocess environment. Use the latest version (`1.3.0`). |
| Backup fails with *permission denied* on Google Drive | `rclone` remote not authenticated. | Click **Authenticate & Connect** again, or run `rclone config create gdrive drive` manually. |
| Restore shows *no snapshots* | Wrong destination (e.g., pointing at a local folder instead of the remote). | Verify `--dest` matches the backup location (`rclone:gdrive:carryover-backup`). |
| `ssh: Permission denied (publickey)` when pushing | Wrong SSH key being offered. | Ensure `~/.ssh/config` contains the `IdentityFile ~/.ssh/carryover_ed25519` block and reload the SSH agent (`ssh-add ~/.ssh/carryover_ed25519`). |
| GUI freezes during Google auth | UI thread blocked. | The auth flow now runs in a background thread; update to the latest build. |

If you encounter a different error, run the command with `--debug` or check `~/.config/carryover/cloud.json` for stored auth info.

---

## Contributing & License

- Fork the repository, create a feature branch, and submit a Pull Request.
- Follow the existing code style (Go for the engine, Python/GTK for the GUI).
- Please keep the README up to date with any new flags or UI changes.

CarryOver is released under the **MIT License**. See the `LICENSE` file for details.

---

*Happy backing up, and enjoy seamless migrations across machines!*