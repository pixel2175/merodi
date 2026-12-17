package watch

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	. "github.com/pixel2175/errs"
	"github.com/pixel2175/merodi/src/utils/log"
)

var (
	clientsMu sync.Mutex
	clients   = make(map[chan string]struct{})
)

const reloadScript = `
<script>
(function connect() {
    const scheme = location.protocol === "https:" ? "wss:" : "ws:";
    const ws = new WebSocket(scheme + location.host + "/merodi_events");
    ws.onmessage = ({ data }) => {
        if (data === "reload") location.reload();
        else if (data.startsWith("open:")) location.href = data.slice(5);
    };
    ws.onclose = () => setTimeout(connect, 1000);
})();
</script>
`

func broadcast(msg string) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	for ch := range clients {
		select {
		case ch <- msg:
		default:
		}
	}
}

func (self *Watcher) send(msg string) {
	if !self.HttpIsWorking {
		log.Warn(log.Title("HTTP"), "host/port was not specified: run `merodi.watch.http(host,port)` to enable http server")
		return
	}
	broadcast(msg)
}

func (self *Watcher) Reload() {
	self.send("reload")
}

func (self *Watcher) Open(file string) {
	self.send("open:" + file)
}

func (self *Watcher) StartHttpServer() {
	var err error
	defer Catch(&err, func(err *error) {
		log.Die(log.Title("HTTP"), "%s", *err)
	})

	routes := map[string]string{"/": self.State.Config.Tree.DraftDest}
	for dir, uri := range self.State.Watch.HttpServer.Mounts {
		routes[path.Join("/", uri)] = dir
	}

	http.HandleFunc("/merodi_events", events)
	for route, dir := range routes {
		prefix := strings.TrimSuffix(route, "/")
		http.Handle(prefix+"/", http.StripPrefix(prefix, serveDraft(dir)))
	}

	addr := net.JoinHostPort(self.State.Watch.HttpServer.Host, self.State.Watch.HttpServer.Port)
	TryE(http.ListenAndServe(addr, nil))
}

func events(w http.ResponseWriter, r *http.Request) {
	var err error
	defer Catch(&err, func(err *error) {
		log.Warn(log.Title("HTTP"), "%s", *err)
	})

	c := TryV(websocket.Accept(w, r, nil))
	defer c.CloseNow()

	ch := make(chan string, 8)
	clientsMu.Lock()
	clients[ch] = struct{}{}
	clientsMu.Unlock()

	defer func() {
		clientsMu.Lock()
		delete(clients, ch)
		clientsMu.Unlock()
	}()

	ctx := c.CloseRead(r.Context())

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			TryE(c.Write(ctx, websocket.MessageText, []byte(msg)))
		}
	}
}

func fail(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	io.WriteString(w, "<h1>"+http.StatusText(code)+"</h1>"+reloadScript)
}

func serveDraft(root string) http.Handler {
	dir := http.Dir(root)
	files := http.FileServer(dir)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var err error
		defer Catch(&err, func(err *error) {
			if errors.Is(*err, os.ErrNotExist) {
				fail(w, http.StatusNotFound)
				return
			}
			log.Warn(log.Title("HTTP"), "%s", *err)
			fail(w, http.StatusInternalServerError)
		})

		name := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
		if name == "." {
			name = "index.html"
		}

		file := TryV(dir.Open(name))
		defer func() { file.Close() }()

		if TryV(file.Stat()).IsDir() {
			if !strings.HasSuffix(r.URL.Path, "/") {
				files.ServeHTTP(w, r)
				return
			}

			name = path.Join(name, "index.html")

			index, err := dir.Open(name)
			TryE(err, func(err error) { files.ServeHTTP(w, r) })

			file.Close()
			file = index
		}

		if !strings.HasSuffix(name, ".html") {
			files.ServeHTTP(w, r)
			return
		}

		content := TryV(io.ReadAll(file))
		script := []byte(reloadScript)

		if i := bytes.LastIndex(content, []byte("</body>")); i >= 0 {
			content = append(content[:i:i], append(script, content[i:]...)...)
		} else {
			content = append(content, script...)
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(content))
	})
}
