# Contributing to KubeLens

Thank you for contributing!

## Guidelines

1. **Keep Kubernetes access strictly read-only** — Never add mutating verbs or access to `secrets`.
2. **Centralize error messages** — Go error strings live in `pkg/errmsg/`; Web UI error strings live in `web/lib/errors/`.
3. **Keep files focused** — Split modules by feature and responsibility rather than accumulating unrelated logic into monolithic files.
4. **Never fake data** — If metrics or resources are unavailable, report that state explicitly.
5. **Validate before opening a PR**:
   - `go mod verify && go vet ./... && go test -race ./...`
   - `cd web && npm audit --audit-level=moderate && npm run lint && npx tsc --noEmit && npm test && npm run build`

