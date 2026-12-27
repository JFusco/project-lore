---
topics: [recovery]
plans: [2026-12-27-04-desktop-stop-and-recovery-257db686a8.md]
issue: 'https://github.com/jfusco/project-lore/issues/8'
issues: ['https://github.com/jfusco/project-lore/issues/8']
---

# Preserve uncertainty across Stop and Continue

A successful check used to settle a write with no known exit if both
process samples were missing. A linked wait now keeps that exit open.
The CLI demo shows Stop, Continue and the late result separately.

In a disposable process check, the waiter received SIGINT. A passive
liveness check found the child still running. The next read saw one marker.
The process later exited with code 1. Redelivery preserved one write.
The CLI received synthetic records. Live Desktop attachment and unattended
reconnection remain untested in this implementation.
