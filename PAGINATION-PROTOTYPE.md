# Standalone pagination prototype

AI-generated experimental implementation for discussion of upstream issue #5. The original repository contains only a placeholder main program and README, not the referenced library. This is not a verified fix of the original go-github implementation, and backwards compatibility cannot be established. The prototype supports typed ListOptions only, not arbitrary embedded option structs or existing endpoint services. Link parsing handles ordinary GitHub pagination links, not the entire HTTP Link grammar.

Run `go test -v -race ./...` with Go 1.22 or newer. No successful test execution is claimed here. Do not submit as a bounty solution unless the maintainer approves both the prototype scope and AI-generated contribution.
