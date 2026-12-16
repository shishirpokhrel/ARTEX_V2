---
name: linux-system-hardening
description: "Audit and harden Linux hosts: SSH, PAM, sudoers, systemd sandboxing, sysctl, nftables, and auditd."
license: MIT
compatibility: ARTEX agents
---

# Linux System Hardening & Host Audit

Review and harden Linux servers and VM images against CIS Linux Benchmarks and modern least-privilege host security practices.

## Core Review Areas

- **Access & Privilege Controls**:
  - **SSH (`sshd_config`)**: Disable `PermitRootLogin`, disable `PasswordAuthentication` (key/cert-based + MFA/bastion only), restrict `AllowUsers`/`AllowGroups`, disable `X11Forwarding` and unused TCP forwarding.
  - **Privilege Escalation**: Audit `/etc/sudoers` for `NOPASSWD: ALL` or wildcard command grants; audit SUID/SGID binaries, world-writable directories/files, cron/systemd timers, and writable `PATH` locations.
- **Service Isolation (`systemd`)**:
  - Harden service units with dedicated non-root `User=`, `DynamicUser=`, `NoNewPrivileges=true`, `ProtectSystem=strict`, `ProtectHome=true`, `PrivateTmp=true`, `PrivateDevices=true`, `CapabilityBoundingSet=`, and `SystemCallFilter=`.
- **Kernel & Network Hardening (`sysctl` & Firewall)**:
  - Verify `nftables`/`iptables`/`ufw` default-deny ingress, minimal listening sockets (`ss -tulpn`), and loopback binding for local-only services.
  - Review kernel hardening parameters (`kernel.kptr_restrict`, `kernel.dmesg_restrict`, `fs.protected_symlinks`/`hardlinks`, `net.ipv4.conf.all.rp_filter`, `net.ipv4.conf.all.accept_redirects=0`, ASLR).
- **MAC, Patching & Auditing**:
  - Verify AppArmor/SELinux in enforcing mode, automated unattended security updates (or immutable image rebuilds), and `auditd` rules for privilege escalation, identity changes, and sensitive file access.

## Deliverable Format

- **Host Hardening Matrix**: `Subsystem | Current Config | Risk | Exact Config / Unit Diff | Verification Command`.
