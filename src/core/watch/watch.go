package watch

import (
	"errors"
	"github.com/pixel2175/merodi/src/core/state"
	"github.com/pixel2175/merodi/src/parser"
	"github.com/pixel2175/merodi/src/utils"
	"os"
	"path/filepath"
	"time"

	. "github.com/pixel2175/errs"

	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	State         *state.State
	HttpIsWorking bool
}

func (self *Watcher) Run(state *state.State, opt *parser.Option) (err error) {
	defer Catch(&err)
	self.State = state

	hs := state.Watch.HttpServer
	if hs.Host != "" && hs.Port != "" {
		self.HttpIsWorking = true
		go self.StartHttpServer()
	}

	watcher := TryV(fsnotify.NewWatcher())
	defer watcher.Close()

	if len(state.Watch.Add) == 0 && len(state.Watch.Recursive) == 0 {
		TryE(watcher.Add(state.Config.Tree.Markdown))
	} else {
		for _, path := range state.Watch.Add {
			TryE(watcher.Add(path))
		}

		for _, path := range state.Watch.Recursive {
			TryE(self.addRecursive(watcher, path))
		}
	}

	TryE(self.State.RunHook("on_start_watching"))

	lastEvents := make(map[string]time.Time)
	const debounce = 100 * time.Millisecond

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if event.Op&fsnotify.Create != 0 && isRecursive(event.Name, state.Watch.Recursive) {
				info, statErr := os.Stat(event.Name)
				if !errors.Is(statErr, os.ErrNotExist) {
					TryE(statErr)
					if info.IsDir() {
						TryE(self.addRecursive(watcher, event.Name))
					}
				}
			}

			now := time.Now()
			if last, ok := lastEvents[event.Name]; ok && now.Sub(last) < debounce {
				continue
			}

			lastEvents[event.Name] = now
			TryE(state.RunHook("on_file_changed", event.Op.String(), event.Name, map[string]any{
				"reload": self.Reload,
				"open":   self.Open,
			}))

		case werr, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			if !errors.Is(werr, utils.ErrAborted) {
				TryE(werr)
			}
		}
	}
}

func (self *Watcher) addRecursive(watcher *fsnotify.Watcher, root string) (err error) {
	defer Catch(&err)

	TryE(filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		TryE(err)

		if entry.IsDir() {
			TryE(watcher.Add(path))
		}

		return nil
	}))

	return nil
}

func isRecursive(path string, roots []string) bool {
	for _, root := range roots {
		rel, err := filepath.Rel(root, path)
		if err == nil && filepath.IsLocal(rel) {
			return true
		}
	}
	return false
}
