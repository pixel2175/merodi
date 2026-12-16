package lua

import (
	"github.com/pixel2175/merodi/src/core/state"
)

func watchModule(st *state.State) any {
	return M{
		"add": func(path string) {
			st.Watch.Add = append(st.Watch.Add, path)
		},

		"add_recursive": func(path string) {
			st.Watch.Recursive = append(st.Watch.Recursive, path)
		},

		"http": func(host string, port string) {
			st.Watch.HttpServer.Host = host
			st.Watch.HttpServer.Port = port
		},

		"http_mount": func(path string, uri string) {
			st.Watch.HttpServer.Mounts[path] = uri
		},
	}
}
