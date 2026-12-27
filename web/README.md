# Local browser

Run `./scripts/build-web` at the repository root to install the npm lockfile,
type-check and compile the frontend into the ignored Go embed directory.
Run `./scripts/go build -o bin/lore ./cmd/lore` and `bin/lore ui --demo`.
For a cached rebuild set `GOPROXY=off`. The executable serves the complete app
without npm, an external CDN or a development server. Build from this checkout
only. Changes to the frontend require a new binary.

## Boundaries

- `connection/` owns the read contract and cancellable refresh. Discard stale
  responses on cleanup and unmount the browser on errors.
- `shell/` owns top-level navigation, filters and paging. `session/` owns the
  session list and summary. `events/` maps observations to display labels.
  `events/drawer/` owns the event, call history and normalized record pages.
- `shared/` contains presentation used by multiple domains. Import from the
  owning module. Keep authorization, retention and evidence decisions in Go.
- Use React 19, strict TypeScript, Tailwind 4 and the pinned Brain UI package.
  Keep Tailwind source detection explicit. Use complete utility names,
  semantic theme tokens and distinct spacing names. The app owns the reset.
  `styles/package-defaults.css` supplies temporary light and drawer definitions pending
  a library release. Remove them on adoption. Use Motion with native dialog
  focus and immediate dismissal when reduced motion is enabled.

## Browser checks

Use only synthetic examples. Filter by client, open the second page of the
checkout marker example and inspect the process exit. Check the turn 1 call
and turn 2 effect. Navigate into call history, back to the originating row
and out with Escape. Repeat on a compact viewport, with reduced motion,
forced colors and both color schemes. Use a disposable approved checkout
to verify that a failed refresh clears both list and drawer.
