package connection

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/JFusco/project-lore/internal/delivery"
	"github.com/JFusco/project-lore/internal/journal"
)

// The local provider and hook have independent, per-launch routes. Neither
// forwards requests. No endpoint can supply an approval or claimed proof.
type host struct {
	desktop                DesktopRunner
	mu                     sync.Mutex
	overlap                atomic.Bool
	closed                 bool
	s                      session
	loop                   *turn
	hookPath, providerPath string
	providerPrefix         string
	localAddr              string
	cancelClient           context.CancelFunc
}

func token() string {
	var b [24]byte
	rand.Read(b[:])
	return "/" + hex.EncodeToString(b[:])
}

func (h *host) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	provider := path == h.providerPath
	unexpectedProviderPost := !provider && r.Method == http.MethodPost &&
		(path == h.providerPrefix || strings.HasPrefix(path, h.providerPrefix+"/"))
	if h.desktop == nil && path != h.hookPath && !provider && !unexpectedProviderPost {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	refuse := func() {
		if provider || unexpectedProviderPost || h.loop != nil {
			h.cancelClient()
		}
		w.WriteHeader(http.StatusBadRequest)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 1650*time.Millisecond)
	defer cancel()
	if !h.mu.TryLock() {
		h.overlap.Store(true)
		refuse()
		return
	}
	defer h.mu.Unlock()
	if h.closed {
		w.WriteHeader(http.StatusGone)
		return
	}
	fail := func() {
		h.s.phase = invalid
		if h.s.receiver != nil {
			h.s.receiver.CloseWindow()
		}
		refuse()
	}
	if h.desktop != nil && (path != h.hookPath && !provider || !localDesktopRequest(r, h.localAddr)) {
		fail()
		return
	}
	if unexpectedProviderPost || h.overlap.Load() || h.s.phase == invalid || ctx.Err() != nil || r.Method != http.MethodPost {
		fail()
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
	if h.overlap.Load() || err != nil || ctx.Err() != nil {
		fail()
		return
	}
	if path == h.hookPath {
		var b []byte
		var err error
		if h.loop != nil {
			b, err = h.loop.hook(ctx, &h.s, raw)
		} else {
			b, err = h.s.hook(ctx, raw)
		}
		if h.overlap.Load() || err != nil || ctx.Err() != nil {
			fail()
			return
		}
		if len(b) == 0 {
			b = []byte("{}")
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err = w.Write(b); err != nil {
			h.s.phase = invalid
		}
		return
	}
	if h.loop != nil {
		if err := h.loop.provider(ctx, &h.s, w, raw); err != nil || ctx.Err() != nil || h.overlap.Load() {
			fail()
		}
		return
	}
	if err := h.s.request(ctx, raw); err != nil || ctx.Err() != nil {
		fail()
		return
	}
	// No model, tool call or forwarding path. The response only closes
	// the native turn so the launch can also check the client's Stop.
	if err := respond(w, h.s.launch.Client); err != nil {
		h.s.phase = invalid
	}
}

type localClient struct {
	desktop             DesktopRunner
	name, binary, route string
}

func findClient(client string) (localClient, error) {
	var executable, route string
	switch client {
	case "claude-code":
		executable, route = "claude", "/v1/messages"
	case "codex-cli":
		executable, route = "codex", "/v1/responses"
	default:
		return localClient{}, errConnection
	}
	binary, err := exec.LookPath(executable)
	if err != nil || !filepath.IsAbs(binary) {
		return localClient{}, errConnection
	}
	return localClient{name: client, binary: binary, route: route}, nil
}

// Run starts one native client in an empty profile with synthetic input.
// The CLI obtains explicit approval of the sample before calling Run.
func Run(ctx context.Context, client string, match bool) (copies int, err error) {
	target, err := findClient(client)
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	dir, err := os.MkdirTemp("", "lore-connection-")
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	base, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return 0, err
	}
	home, root, store := filepath.Join(base, "home"), filepath.Join(base, "project"), filepath.Join(base, "operator")
	for _, p := range []string{home, root, store} {
		if err = os.Mkdir(p, 0700); err != nil {
			return 0, err
		}
	}
	registry, err := journal.OpenRegistry(ctx, store)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, registry.Close()) }()
	c, l, err := sample(ctx, registry, root)
	if err != nil {
		return 0, err
	}
	prompt := unrelated
	if match {
		prompt = task
	}
	launch := delivery.Launch{
		Client: client, Root: root, Prompt: prompt,
		IsolatedRoot: true, SyntheticFixture: true,
		Policy: journal.EnvelopePolicy{Limit: 1000, Inline: true},
	}
	prefix := token()
	clientCtx, cancelClient := context.WithCancel(ctx)
	defer cancelClient()
	h := &host{hookPath: token(), providerPath: prefix + target.route, providerPrefix: prefix, cancelClient: cancelClient, s: session{checkout: c, approved: l, launch: launch}}
	if err = h.execute(ctx, clientCtx, target.binary, home); err != nil {
		return 0, err
	}
	return h.s.result(ctx)
}

func (h *host) execute(ctx, clientCtx context.Context, binary, home string) error {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	h.localAddr = listener.Addr().String()
	origin := "http://" + h.localAddr
	var cmd *exec.Cmd
	if h.desktop == nil {
		cmd, err = command(clientCtx, binary, home, h.s.launch, origin+h.hookPath, origin+h.providerPrefix, h.loop != nil)
		if err != nil {
			return err
		}
	} else if h.loop == nil || h.loop.patch == nil || h.s.launch.Client != "codex-desktop" || !h.s.launch.IsolatedRoot || !h.s.launch.SyntheticFixture {
		return errConnection
	}
	srv := http.Server{
		Handler: h, BaseContext: func(net.Listener) context.Context { return ctx },
		DisableGeneralOptionsHandler: h.desktop != nil,
		ReadTimeout:                  1800 * time.Millisecond, WriteTimeout: 1800 * time.Millisecond,
		MaxHeaderBytes: 32 << 10, ErrorLog: log.New(io.Discard, "", 0),
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	if h.desktop != nil {
		var raw []byte
		raw, err = h.desktop(clientCtx, h.s.launch.Root, h.s.launch.Prompt, origin+h.hookPath, origin+h.providerPath, func(start []byte) error {
			return h.beforeDesktopSend(clientCtx, start)
		})
		if err == nil && len(raw) > 0 && len(raw) <= 64<<10 {
			h.loop.desktopStream = append([]byte(nil), raw...)
		} else {
			err = errConnection
		}
	} else if h.loop != nil {
		err = h.loop.run(cmd)
	} else {
		err = cmd.Run()
	}
	drain, stopDrain := context.WithTimeout(ctx, 2*time.Second)
	defer stopDrain()
	closeErr := srv.Shutdown(drain)
	if closeErr != nil {
		_ = srv.Close()
	}
	serveErr := <-done
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	if h.overlap.Load() || err != nil || closeErr != nil || !errors.Is(serveErr, http.ErrServerClosed) || ctx.Err() != nil || clientCtx.Err() != nil || h.s.phase != complete {
		return errConnection
	}
	return nil
}
