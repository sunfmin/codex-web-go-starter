package agents

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/qor5/web/v3"
	. "github.com/theplant/htmlgo"
)

// greetingAction demonstrates how we register event handlers alongside QOR5 pages.
const greetingAction = "setGreeting"

// GreetingPage mirrors a typical QOR5 page handler: it reads query params,
// composes HTMLGo components, and wires Plaid events for client interaction.
func GreetingPage(ctx *web.EventContext) (web.PageResponse, error) {
	name := ctx.Param("name")
	if name == "" {
		name = "Guest"
	}

	body := Div(
		H2(fmt.Sprintf("Hello, %s", name)).Class("text-xl font-semibold"),
		Button("Wave").
			Class("mt-4 px-3 py-2 bg-indigo-600 text-white rounded").
			Attr("@click", web.Plaid().EventFunc(greetingAction).Query("name", "QOR5").Go()),
	).Class("space-y-4")

	return web.PageResponse{Body: body}, nil
}

// SetGreeting shows how server-side event handlers can mutate state and push
// additional client logic alongside a reload.
func SetGreeting(ctx *web.EventContext) (web.EventResponse, error) {
	name := ctx.Param("name")
	if name == "" {
		name = "Guest"
	}

	resp := web.EventResponse{Reload: true}
	safeName := template.JSEscapeString(name)
	web.AppendRunScripts(&resp, fmt.Sprintf("console.log('Hi %s')", safeName))
	return resp, nil
}

// exampleLayout recreates the starter layout with Tailwind injected globally so
// the examples render identically to the running application.
func exampleLayout(in web.PageFunc) web.PageFunc {
	return func(ctx *web.EventContext) (web.PageResponse, error) {
		ctx.Injector.TailHTML(`
<script src='/main.js'></script>
`)

		ctx.Injector.HeadHTML(`
<script src="https://cdn.tailwindcss.com"></script>
<style>
	[v-cloak] {
		display: none;
	}
</style>
`)

		return in(ctx)
	}
}

func ExampleGreetingPage() {
	w := web.New()

	mux := http.NewServeMux()
	mux.Handle("/greet", w.Page(exampleLayout(GreetingPage)).EventFuncs(greetingAction, SetGreeting))

	req := httptest.NewRequest(http.MethodGet, "/greet", nil)
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	fmt.Println(rr.Code)
	fmt.Println(strings.Contains(rr.Body.String(), "Hello, Guest"))
	// Output:
	// 200
	// true
}

func Example_htmlgoComponent() {
	card := Div(
		H2("Hello").Class("text-xl font-semibold"),
		P(Text("This block uses Tailwind utilities.")),
	).Class("rounded-lg border border-slate-200 bg-white p-4")

	html, err := card.MarshalHTML(context.Background())
	if err != nil {
		panic(err)
	}

	fmt.Println(string(html))
	// Output:
	// <div class='rounded-lg border border-slate-200 bg-white p-4'>
	// <h2 class='text-xl font-semibold'>Hello</h2>
	//
	// <p>This block uses Tailwind utilities.</p>
	// </div>
}
