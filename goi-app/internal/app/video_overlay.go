package app

import (
	"fmt"
	"time"

	"github.com/loissascha/goi"
	"github.com/loissascha/goi/icons"
	"github.com/loissascha/goi/video"
)

type videoOverlayState struct {
	activity  uint64
	hideAt    time.Time
	volume    float32
	focusPlay bool
}

func (a *App) drawVideoOverlay(u *goi.UI, player *video.Player, s video.State, topTitle string, showNext bool, homeAction func(), backAction func()) bool {
	advance := false
	overlay, _ := a.router.State().(*videoOverlayState)
	if overlay == nil {
		overlay = &videoOverlayState{volume: 1, focusPlay: true}
		a.router.SetState(overlay)
	}

	video.Overlay(u, player, func(u *goi.UI) {
		window := u.Window()
		fullscreen := window.State().Fullscreen
		now := u.Now()
		if overlay.activity != u.InputActivity() || overlay.hideAt.IsZero() || !s.Playing {
			overlay.activity = u.InputActivity()
			overlay.hideAt = now.Add(4 * time.Second)
		}
		hidden := false
		if s.Ready && s.Playing && !s.Buffering && !s.Ended && s.Err == nil {
			if !now.Before(overlay.hideAt) {
				window.HideCursor()
				overlay.focusPlay = true
				if !showNext {
					return
				}
				hidden = true
			} else {
				u.RequestRedrawAt(overlay.hideAt)
			}
		}

		audio, subs := player.AudioTracks(), player.Subtitles()
		compact := u.AvailableWidth() < 660
		rows := 2
		if compact {
			rows++
		}
		if len(audio) > 1 || len(subs) > 0 {
			rows++
		}
		u.Theme.Height, u.Theme.Gap = 36, 6
		const padding = 12
		height := float32(rows)*(u.Theme.Height+u.Theme.Gap) - u.Theme.Gap + 2*padding
		// Keep the target stationary when pointer movement reveals the controls.
		if showNext {
			layer := *u
			layer.Space(layer.AvailableHeight() - height - padding - layer.Theme.Height)
			row := layer.Split(goi.Flex(1), goi.Fixed(170), goi.Fixed(padding))
			advance = row[1].Button("nextEpisode", "Next Episode", layer.PrimaryButton())
		}
		if hidden {
			return
		}

		clock := func(d time.Duration) string {
			t := max(0, int(d.Seconds()))
			if t >= 3600 {
				return fmt.Sprintf("%d:%02d:%02d", t/3600, t/60%60, t%60)
			}
			return fmt.Sprintf("%d:%02d", t/60, t%60)
		}
		status := clock(s.Position) + " / " + clock(s.Duration)
		switch {
		case s.Err != nil:
			status = s.Err.Error()
		case s.Buffering:
			status = "Buffering…"
		case !s.Ready:
			status = "Loading…"
		case s.Duration <= 0:
			status = clock(s.Position)
		}

		// Top Panel
		u.Panel(goi.PanelStyle{
			Background: goi.LinearGradient(goi.Color{A: 235}, goi.Color{A: 100}),
			Padding:    padding,
		}, func(u *goi.UI) {
			controls := u.Split(goi.Dynamic(), goi.Dynamic(), goi.Flex(1))
			homeIcon := icons.Lucide().Lookup(icons.Home, 64)
			backIcon := icons.Lucide().Lookup(icons.Back, 64)
			navButton := u.GhostButton()
			navButton.FontSize = 64
			if controls[0].IconButton("homeButton", homeIcon, "", navButton) {
				homeAction()
			}
			if controls[1].IconButton("backButton", backIcon, "", navButton) {
				backAction()
			}
			controls[2].Label(topTitle)
		})
		// -------

		// Spacer
		u.Space(u.AvailableHeight() - height)

		// Bottom Panel
		u.Panel(goi.PanelStyle{
			Background: goi.LinearGradient(goi.Color{A: 100}, goi.Color{A: 235}),
			Padding:    padding,
		}, func(u *goi.UI) {
			// Audio Tracks & Subtitles
			if len(audio) > 1 || len(subs) > 0 {
				sound, captions := u, u
				if len(audio) > 1 && len(subs) > 0 {
					tracks := u.Columns(2)
					sound, captions = tracks[0], tracks[1]
				}
				// Audio Tracks
				if len(audio) > 1 {
					label, next := "Default", 0
					for i, track := range audio {
						if track.ID == s.AudioTrackID {
							label, next = track.Label, (i+1)%len(audio)
						}
					}
					if s.AudioTrackErr != nil {
						label = "Unavailable"
					}
					if sound.Button("audio", "Audio: "+label, u.GhostButton()) {
						player.SelectAudioTrack(audio[next].ID)
					}
				}
				// Subtitles
				if len(subs) > 0 {
					label, next := "Off", 0
					for i, track := range subs {
						if track.ID == s.SubtitleID {
							label, next = track.Label, i+1
						}
					}
					if s.SubtitleLoading {
						label += "…"
					} else if s.SubtitleErr != nil {
						label = "Unavailable"
					}
					if captions.Button("subtitles", "Subtitles: "+label, u.GhostButton()) {
						id := ""
						if next < len(subs) {
							id = subs[next].ID
						}
						player.SelectSubtitle(id)
					}
				}
			}
			// -----------

			// Timeline & Status
			if s.Duration > 0 && s.Err == nil {
				timeline := u.Split(goi.Flex(1), goi.Fixed(158))
				position := float32(s.Position.Seconds())
				if timeline[0].Slider("seek", &position, 0, float32(s.Duration.Seconds())) {
					player.Seek(time.Duration(float64(position) * float64(time.Second)))
				}
				timeline[1].Label(status, goi.LabelStyle{Align: goi.AlignCenter})
			} else {
				u.Label(status)
			}

			// Play and -10 , +10 Buttons
			transport, volume := u, u
			if !compact {
				row := u.Split(goi.Fixed(270), goi.Flex(1))
				transport, volume = row[0], row[1]
			}
			play := "Play"
			if s.Ended {
				play = "Replay"
			} else if s.Playing {
				play = "Pause"
			}
			buttons := transport.Columns(3)
			if overlay.focusPlay {
				buttons[1].Focus("play")
				overlay.focusPlay = false
			}
			if buttons[0].Button("back", "-10 s", u.GhostButton()) || u.KeyPressed('J') {
				player.Seek(s.Position - 10*time.Second)
			}
			if buttons[1].Button("play", play, u.PrimaryButton()) || u.KeyPressed('K') || u.Shortcut(goi.ModNone, goi.KeySpace) {
				if s.Playing && !s.Ended {
					player.Pause()
				} else {
					player.Play()
				}
			}
			if buttons[2].Button("forward", "+10 s", u.GhostButton()) || u.KeyPressed('L') {
				player.Seek(s.Position + 10*time.Second)
			}
			// ------------

			// Mute, Fullscreen, Volume Controls
			mute, screen := "Mute", "Fullscreen"
			if s.Volume > 0 {
				overlay.volume = s.Volume
			} else {
				mute = "Unmute"
			}
			if fullscreen {
				screen = "Exit fullscreen"
			}

			controls := volume.Split(goi.Fixed(86), goi.Flex(1), goi.Fixed(200), goi.Fixed(134))
			if controls[0].Button("mute", mute, u.GhostButton()) {
				if s.Volume > 0 {
					player.SetVolume(0)
				} else {
					player.SetVolume(overlay.volume)
				}
			}

			if controls[2].Slider("volume", &s.Volume, 0, 1) {
				player.SetVolume(s.Volume)
			}
			if u.State("seek").Pressed || u.State("volume").Pressed {
				overlay.hideAt = now.Add(4 * time.Second)
			}
			if controls[3].Button("fullscreen_toggle_button", screen, u.GhostButton()) || u.KeyPressed('F') {
				window.SetFullscreen(!fullscreen)
			}
			if fullscreen && u.Shortcut(goi.ModNone, goi.KeyEscape) {
				window.SetFullscreen(false)
			}
			// -------------
		})
	})
	return advance
}
