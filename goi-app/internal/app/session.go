package app

import (
	"github.com/loissascha/localstream/goi-app/internal/config"
	"github.com/loissascha/localstream/goi-app/internal/localstream"
	"github.com/loissascha/localstream/goi-app/internal/ui/path"
)

type session struct {
	server     config.Server
	profile    string
	generation uint64
	pending    <-chan error
	err        error
}

func (a *App) syncSession() bool {
	ctx, s := a.apx, &a.session
	server := ctx.Config.ActiveServer()
	profile := ctx.Config.ActiveProfile()
	if server == nil {
		if ctx.LClient != nil {
			a.Close()
			ctx.LClient = nil
			*s = session{generation: s.generation + 1}
		}
		return true
	}
	if ctx.LClient == nil || *server != s.server || (s.profile != "" && profile != s.profile) {
		a.Close()
		*s = session{server: *server, generation: s.generation + 1}
		ctx.LClient = localstream.NewLocalstream(server.Address)
		ctx.LClient.OnLibraryChanged = ctx.Waker.RequestRedraw
	}
	if profile == "" {
		return true
	}
	s.profile = profile
	if s.pending != nil {
		select {
		case s.err = <-s.pending:
			s.pending = nil
		default:
			return false
		}
	}
	if s.err != nil {
		return false
	}
	if ctx.LClient.LoggedIn() {
		return true
	}
	// Only the login worker uses this client until it publishes its result.
	// Changing sessions discards the channel and client together.
	result := make(chan error, 1)
	s.pending = result
	client, waker := ctx.LClient, ctx.Waker
	go func() { result <- client.Login(profile); waker.RequestRedraw() }()
	return false
}

func (a *App) redirect(r *route) string {
	client := a.apx.LClient
	switch {
	case client == nil:
		if r == nil || r.access != public {
			return path.ServerSelection
		}
	case !client.LoggedIn():
		if r == nil || r.access != requiresServer {
			return path.ProfileSelection
		}
	case r == nil || r.access != requiresLogin:
		return path.Home
	case r.layout == fullscreen && (a.playback == nil || a.playback.path != a.router.Path()):
		return path.Home
	}
	return ""
}
