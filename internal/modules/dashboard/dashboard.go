package dashboard

import (
	"net/http"
	"time"

	"github.com/qor5/web/v3"
	. "github.com/theplant/htmlgo"
)

const ActionRefreshStats = "refreshStats"

// Register attaches the dashboard page and events to the mux using the shared
// builder and layout wrapper.
func Register(mux *http.ServeMux, builder *web.Builder, wrap func(web.PageFunc) web.PageFunc) {
	mux.Handle("/dashboard", builder.Page(wrap(Page)).EventFuncs(ActionRefreshStats, RefreshStats))
}

// Page renders a Tailwind dashboard snapshot that highlights the pattern for
// composing stats cards with HTMLGo.
func Page(ctx *web.EventContext) (web.PageResponse, error) {
	body := Div(
		H1("Dashboard").Class("text-2xl font-semibold text-slate-900"),
		P(Text("Snapshot updated "+time.Now().Format(time.Kitchen))).Class("text-slate-500"),
		Div(
			Div(
				H2("Active Users").Class("text-sm font-medium text-slate-500 uppercase tracking-wide"),
				H3("128").Class("text-3xl font-semibold text-slate-900"),
			).Class("flex-1"),
			Div(
				H2("Conversion").Class("text-sm font-medium text-slate-500 uppercase tracking-wide"),
				H3("4.2%").Class("text-3xl font-semibold text-emerald-600"),
			).Class("flex-1"),
		).Class("mt-6 grid grid-cols-1 gap-4 sm:grid-cols-2 bg-white p-4 rounded-lg border border-slate-200"),
		Button("Refresh stats").Class("mt-6 inline-flex items-center px-4 py-2 rounded-md bg-indigo-600 text-white hover:bg-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-400").
			Attr("@click", web.Plaid().EventFunc(ActionRefreshStats).Go()),
	).Class("max-w-3xl mx-auto mt-12 space-y-6")

	return web.PageResponse{Body: body}, nil
}

// RefreshStats handles the Plaid event by reloading the page so the timestamp
// and metrics can refresh.
func RefreshStats(ctx *web.EventContext) (web.EventResponse, error) {
	return web.EventResponse{Reload: true}, nil
}
