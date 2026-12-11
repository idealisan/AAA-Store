package pages

import (
	"github.com/idealisan/AAA-Store/internal/data"
	"github.com/idealisan/AAA-Store/internal/state"
)

// openDetail 切换详情页。
func openDetail(store *state.Store, app *data.App) {
	store.DetailApp.Set(app)
	store.Navigate("detail")
}

// openSettings 切换设置页。
func openSettings(store *state.Store) {
	store.Navigate("settings")
}

// goHome 返回发现页。
func goHome(store *state.Store) {
	store.Navigate("home")
}
