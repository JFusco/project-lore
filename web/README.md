# Local browser

Run `./scripts/build-web` at the repository root to install the npm lockfile,
type-check and compile the frontend into the ignored Go embed directory.
Run `./scripts/go build -o bin/lore ./cmd/lore` and `bin/lore ui --demo`.
For a cached rebuild set `GOPROXY=off`. The executable serves the complete app
without npm, an external CDN or a development server. Build from this checkout
only. Changes to the frontend require a new binary.

## Boundaries

- `health/` renders public status and cancels refreshes when hidden or unmounted.
  Use only the authenticated local API. The Go monitor owns remote requests.
- `connection/` owns the local API contract and cancellable refresh. Discard stale
  responses on cleanup and unmount the browser on errors.
- `shell/` owns top-level navigation, filters and paging. `session/` owns the
  session list, call summary and turn exchange. `events/` maps observations to display labels.
  `events/drawer/` owns the event, call history and normalized record pages.
- `review/` owns queue selection, evidence and the explicit decision dialog.
  Bind an open dialog to the exact version shown. Never auto-submit or
  retry a write. A changed selection must discard the previous editor.
- `shared/` contains presentation used by multiple domains. Import from the
  owning module. Keep authorization, retention and evidence decisions in Go.
- Use React 19, strict TypeScript, Tailwind 4 and the pinned Brain UI package.
  Keep Tailwind source detection explicit. Use complete utility names,
  semantic theme tokens and distinct spacing names. The app owns the reset.
  Brain UI provides scoped light colors and drawer styles. Follow the system
  theme on the document root. Motion consumes the shared timing tokens in
  seconds, including when CSS is minified. Keep native dialog focus and
  immediate dismissal when reduced motion is enabled. Full values use the
  native Brain UI modal. Keep the dialog mounted during both transitions.
  Escape should close only the topmost surface.

## Browser checks

Use only synthetic examples. Filter by client, open the second page of the
checkout marker example and inspect the process exit. Check the turn 1 call
and turn 2 effect. Navigate into call history, back to the originating row
and out with Escape. Repeat on a compact viewport, with reduced motion,
forced colors and both color schemes. Use a disposable approved checkout
to verify that a failed refresh clears list, drawer and review dialog.
Follow a checked write to its case and back. Compare approval, rejection
and replacement with CLI results. Change the evidence from the CLI while
the dialog is open and ensure the stale submission cannot save. Keep the
demo read-only. Run these checks with external requests blocked.
