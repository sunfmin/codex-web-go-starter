package server

import (
	"net/http"

	"github.com/qor5/web/v3"
	"github.com/sunfmin/codex-web-go-starter/internal/modules/dashboard"
	"github.com/sunfmin/codex-web-go-starter/internal/modules/home"
)

func New() *http.ServeMux {
	builder := web.New()

	mux := http.NewServeMux()
	mux.Handle("/main.js",
		builder.PacksHandler("text/javascript",
			web.JSVueComponentsPack(),
			web.JSComponentsPack()))

	home.Register(mux, builder, layout)
	dashboard.Register(mux, builder, layout)

	return mux
}

func layout(in web.PageFunc) web.PageFunc {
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
