# CLAUDE.md

## After every code change

Once tests pass (`go test ./...`), always reinstall the binary so the `kb` on PATH is current:

```sh
go install ./cmd/kb
```

The user runs the installed `kb` (in `~/go/bin`), so changes don't take effect until this is done.
