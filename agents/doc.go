// Package agents captures agent-friendly documentation for integrating
// github.com/qor5/web/v3 with github.com/theplant/htmlgo inside this starter.
// The examples here compile under go test so automated tooling can trust them.
//
// Layout wiring
//
//   - internal/platform/server holds the HTTP mux factory. It constructs the
//     QOR5 builder, applies the Tailwind-enabled layout, and exposes Vue
//     component packs via /main.js. Modules such as internal/modules/home and
//     internal/modules/dashboard register their pages against this mux.
//   - Layout helpers inject the Tailwind CDN script and hide v-cloak elements so
//     HTMLGo fragments can rely on utility classes when rendered in the browser.
//
// HTMLGo composition
//
//   - Components such as Div, H2, and P build the DOM tree. Use Class(...) to
//     apply Tailwind utilities or Attr(...) for Vue bindings.
//   - Cards, forms, and other widgets can be composed by nesting builders and
//     marshalled into HTML with MarshalHTML for assertions in tests.
//
// Event lifecycles
//
//   - internal/modules/<name> packages keep page funcs and their Plaid events
//     together. Use web.Plaid().EventFunc(...) to describe client events and
//     register matching Go handlers with EventFuncs(...).
//   - AppendRunScripts lets handlers push imperative client logic alongside a
//     reload, matching the patterns in the runnable examples below.
package agents
