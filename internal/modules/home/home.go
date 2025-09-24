package home

import (
	"net/http"
	"time"

	"github.com/qor5/web/v3"
	. "github.com/theplant/htmlgo"
)

const ActionDoAction1 = "doAction1"

// Register attaches the home page and its events to the provided mux using the
// shared builder and layout wrapper.
func Register(mux *http.ServeMux, builder *web.Builder, wrap func(web.PageFunc) web.PageFunc) {
	mux.Handle("/", builder.Page(wrap(Page)).EventFuncs(ActionDoAction1, DoAction))
}

// Page renders a small Tailwind-styled home screen showing the current time.
func Page(ctx *web.EventContext) (web.PageResponse, error) {
	body := Div(
		Div(
			Text("Current time"),
		).Class("text-sm font-medium text-slate-500 uppercase tracking-wide"),
		H1(time.Now().Format(time.RFC1123)).Class("text-2xl font-semibold text-slate-900 mb-4"),
		Button("DoAction1").Class("px-4 py-2 rounded-md bg-indigo-600 text-white hover:bg-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-400").
			Attr("@click", web.Plaid().EventFunc(ActionDoAction1).Query("id", "1").Go()),
	).Class("max-w-xl mx-auto mt-12 space-y-4")

	return web.PageResponse{Body: body}, nil
}

// DoAction handles the DoAction1 Plaid event by reloading the page.
func DoAction(ctx *web.EventContext) (web.EventResponse, error) {
	return web.EventResponse{Reload: true}, nil
}
