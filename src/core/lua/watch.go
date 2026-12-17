package lua

import (
	"fmt"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/pixel2175/merodi/src/core/state"
	"github.com/pixel2175/merodi/src/utils/log"

	. "github.com/pixel2175/errs"
)

func watchModule(st *state.State) any {
	defer Catch(new(error))
	return M{
		"add": func(file string) {
			defer Catch(new(error), func(err *error) {
				warn(st, "cannot watch %q: %v", file, *err)
			})
			required("path", file)
			TryV(os.Stat(file))
			st.Watch.Add = append(st.Watch.Add, file)
		},

		"add_recursive": func(dir string) {
			required("path", dir)
			checkDir(st, dir)
			st.Watch.Recursive = append(st.Watch.Recursive, dir)
		},

		"http": func(host string, port string) {
			required("host", host)
			if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
				TryE(fmt.Errorf("port must be a number from 1 to 65535, got %q", port))
			}
			if st.Watch.HttpServer.Port != "" {
				warn(st, "http was already set, replacing it")
			}
			st.Watch.HttpServer.Host = host
			st.Watch.HttpServer.Port = port
		},

		"http_mount": func(dir string, uri string) {
			required("folder", dir)
			required("route", uri)
			if strings.ContainsAny(uri, " \t{}") {
				TryE(fmt.Errorf("route %q cannot contain spaces or braces", uri))
			}
			checkDir(st, dir)

			route := path.Join("/", uri)
			for other, used := range st.Watch.HttpServer.Mounts {
				if other == dir {
					warn(st, "%q was already mounted on %q, replacing it", dir, used)
				} else if path.Join("/", used) == route {
					warn(st, "route %q is already used by %q, only one is served", route, other)
				}
			}
			st.Watch.HttpServer.Mounts[dir] = route
		},
	}
}

func warn(st *state.State, format string, args ...any) {
	log.Warn(st.Lua.Context.Where(1) + " " + fmt.Sprintf(format, args...))
}


func checkDir(st *state.State, path string) {
	info, err := os.Stat(path)
	switch {
	case err != nil:
		warn(st, "cannot open folder %q: %v", path, err)
	case !info.IsDir():
		warn(st, "%q is not a folder", path)
	}
}

func required(name, value string) {
	if value == "" {
		TryE(fmt.Errorf("%s cannot be empty", name))
	}
}
