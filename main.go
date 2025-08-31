package main

import (
	"context"
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

// App struct
type App struct {
	ctx         context.Context
	todoService *TodoService
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		todoService: NewTodoService(),
	}
}

// OnStartup is called when the app starts up. The context provided
// will be saved and can be used to call the runtime methods
func (a *App) OnStartup(ctx context.Context) {
	a.ctx = ctx
}

// GetTodos returns all todos (exposed to frontend)
func (a *App) GetTodos() []TodoItem {
	return a.todoService.GetTodos()
}

// AddTodo adds a new todo (exposed to frontend)
func (a *App) AddTodo(text string) error {
	return a.todoService.AddTodo(text)
}

// ToggleTodo toggles todo completion (exposed to frontend)
func (a *App) ToggleTodo(id string) error {
	return a.todoService.ToggleTodo(id)
}

// DeleteTodo deletes a todo (exposed to frontend)
func (a *App) DeleteTodo(id string) error {
	return a.todoService.DeleteTodo(id)
}

// ClearCompleted removes all completed todos (exposed to frontend)
func (a *App) ClearCompleted() error {
	return a.todoService.ClearCompleted()
}

// GetStats returns todo statistics (exposed to frontend)
func (a *App) GetStats() map[string]int {
	return a.todoService.GetStats()
}

// Quit terminates the application (exposed to frontend)
func (a *App) Quit() {
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

func main() {
	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "Veyhe - Sticky Todo Notes",
		Width:  420,
		Height: 500,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 44, G: 44, B: 44, A: 0},
		OnStartup:        app.OnStartup,
		Frameless:        true,
		AlwaysOnTop:      false,
		MinWidth:         350,
		MinHeight:        400,
		MaxWidth:         500,
		MaxHeight:        700,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			DisableWindowIcon: false,
		},
		Mac: &mac.Options{
			About: &mac.AboutInfo{
				Title:   "Veyhe - Sticky Todo Notes",
				Message: "© 2024 Veyhe",
				Icon:    icon,
			},
		},
		Linux: &linux.Options{
			Icon: icon,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}