# Support

## Self-service first

Most questions are answered by the product itself:

```
assureweave doctor          # is the environment capable?
assureweave help            # commands, flags, exit codes
assureweave check X --explain   # exactly which critical obligations failed
assureweave --json <cmd>    # machine output for scripting
```

Then:

- [docs/troubleshooting.md](docs/troubleshooting.md) — organized by exit code.
- [docs/reference.md](docs/reference.md) — every flag, limit, and state.
- [docs/limitations.md](docs/limitations.md) — what a pass does not mean.
- [docs/tutorial.md](docs/tutorial.md) — the first-run walkthrough.

## Reporting a problem

Open an issue in this repository's tracker with the product version, the
exact command, its exit code, and the `diagnostic_id` from the JSON error
object. A minimal reproducing contract helps more than a description.

For security issues, follow [SECURITY.md](SECURITY.md) instead.

## What support is and is not

There is no hosted service, managed control plane, or paid support tier
associated with this repository. No service-level agreement is offered. A
maintainer may publish a monitored contact and a support offering later;
until then, the tracker is the channel.

The product works entirely offline and without an account, so nothing about
your ability to use it depends on a support channel existing.
