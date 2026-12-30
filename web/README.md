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

## Memory graph

Open **Memory graph** in the local app. Choose a lesson or draft to inspect
the cases, review and current record. Choose **Tool calls** for observations
in a recent session. Each view shows up to two paths at once. Select a node
with the keyboard or pointer to see its details and neighbors. Open the
original review or session to inspect its full evidence.

The moving dots show relationships among retained records. They do not
indicate a running process, a causal relationship or a new approval. A
dashed link indicates a held path, such as an unresolved result or evidence
outside the reviewed version. The graph starts paused with reduced motion.
Supervised repairs can show a change without a tool identity. The governing
domain remains unassigned because the journal has no ownership field.

The `memory/` components use the same recent sessions and review detail as
the rest of the app. They issue no writes. In the synthetic demo, compare
the two JSON layout examples. Verify pause and play, a missing result with
no moving dot beyond the gap, and a tool with an unknown exit. Switching
examples or losing approval must clear the old record. Run
`node --test web/tests/memory.test.mjs` for version and support checks.
