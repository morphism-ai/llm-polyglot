# LLM Polyglot

LLM Polyglot is a Go library that translates request, response, and streaming
payloads between different LLM provider API dialects.

It uses a hub-and-spoke design: every payload is converted into a
provider-neutral intermediate representation (IR) and back out, so any
supported dialect can be converted to any other without writing N² pairwise
mappers.

## License

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).
