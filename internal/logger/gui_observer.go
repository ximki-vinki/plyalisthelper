package logger

import (
	"context"
	"fmt"
	"plyalisthelper/internal/models"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type GUIObserver struct {
	ctx context.Context
}

func NewGUIObserver(ctx context.Context) *GUIObserver {
	return &GUIObserver{ctx: ctx}
}

func (o *GUIObserver) OnNewLog(entry models.LogEntry) {
	if o.ctx != nil {
		runtime.EventsEmit(o.ctx, "log_entry", entry)
	} else {
		fmt.Println("GUIObserver: Context is nil, cannot emit event")
	}
}

// LogObserver interface
type LogObserver interface {
	OnNewLog(entry models.LogEntry)
}
