## What and why

<!-- One or two sentences. Link the issue if there is one: "Fixes #123". -->

## How it was tested

<!-- Commands you ran, manual steps, screenshots for interface changes. -->

## Checklist

- [ ] `gofmt -l .` prints nothing, `go vet` and `go test -race ./...` pass
- [ ] `npm run typecheck` and `npm test` pass in `frontend/`
- [ ] Tests use temporary folders and the in-memory secret store, never real settings or credentials
- [ ] New texts exist in both English and Russian
- [ ] README, built-in help and `CHANGELOG.md` are updated if users can see the change
- [ ] No secrets, real host names or personal data in the code, tests or screenshots
