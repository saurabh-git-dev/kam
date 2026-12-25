---
name: add-route
description: How to add or change an address of the kam API in an area of internal/core, with what it reads and answers and the flags the middleware reads. Use before touching internal/core.
---

# Add a route

1. **Pick the area:** the route goes in `internal/core/<area>/routes.go`, in `func (s Handlers) Routes(g *spec.Group)`
   (or a second function such as `PublicRoutes` when it hangs on another group), and its handler in the area's
   `handlers*.go`. `internal/core/router.go` mounts each area on its group with the middleware: `public.go` for
   sign-in, OAuth and health, the private group for `/api/me…`, `/api/settings…` for settings, and the project group
   for `/api/v1/projects/:key…`. A new area adds one line there. `docs/routes.md` shows where each address is.

   A provider declares its own addresses in its folder, with `provider.Addressed` (the
   [add-provider skill](../add-provider/SKILL.md)); `providers.go` puts them in place once for each provider, among
   them its addresses about one work item, and `router.go` says where.

   The OpenAPI tag comes from the handler's package. An area that keeps an older tag says so with `g.In("<tag>")`, and
   `g.Named(T{}, "Name")` keeps a schema's name when two packages have a type of the same name.

2. **Declare it** on the group with the middleware it needs: `.Reads(T{})`, `.Query(T{})`, `.Returns(200, A{})` and
   `.Problems(…)`, as the [add-feature skill](../add-feature/SKILL.md) says.
3. **Flags**, when the middleware must treat it differently, go on the route with `.Is(…)`:
   - `base.OpenWhenArchived`: it may still change something in an archived project;
   - `base.Personal`: the change is the reader's own and is not announced to open boards;
   - `base.BeforeLinking`: it works before a required sign-in provider is linked;
   - `base.AnyOrigin`: programs outside a browser call it (OAuth, MCP);
   - `base.Signed`: another service calls it and the handler checks its signature.
   - `base.Commenting`: it changes a work item only by posting a comment, so an app with the right to write comments
     may use it. A provider marks its route with `.Comments()`.

   `internal/core/flags_test.go` lists the routes of each flag: add yours there.
4. Run `KAM_UPDATE_ROUTES=1 go test ./internal/core -run TestRoutesDocument`, then read `docs/routes.md` to see it in
   place. The API description and the web app's client are not in git: to call the new route from the web app, run
   `pnpm generate` in `ui/`, which writes both.
5. **Test who may not:** an end-to-end test in `test/core/<area>` calls it as someone without the right, and as someone who can't read the
   project or item, and expects the refusal ([add-test](../add-test/SKILL.md)).
