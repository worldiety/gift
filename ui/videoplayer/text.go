package videoplayer

import (
	"github.com/worldiety/gift/ui"
	"github.com/worldiety/i18n"
	"golang.org/x/text/language"
)

// The texts of the player are resources of package i18n, in [i18n.Default]
// under keys that begin with gift.videoplayer., in English and German. They
// speak the language of the device, [ui.SetLanguage], and a program adds a
// language or changes a text there, as for the texts of package ui.

func str(key, en, de string) i18n.StrHnd {
	return i18n.MustString(i18n.Key("gift.videoplayer."+key), i18n.Values{language.English: en, language.German: de})
}

func vstr(key, en, de string) i18n.VarStrHnd {
	return i18n.MustVarString(i18n.Key("gift.videoplayer."+key), i18n.Values{language.English: en, language.German: de})
}

func qstr(key string, en, de i18n.Quantities) i18n.QStrHnd {
	return i18n.MustQuantityString(i18n.Key("gift.videoplayer."+key), i18n.QValues{language.English: en, language.German: de})
}

// What a screen reader says for the picture and the controls.
var (
	txtVideo      = str("video", "Video", "Video")
	txtPlay       = str("play", "Play", "Wiedergabe")
	txtPause      = str("pause", "Pause", "Pause")
	txtBack       = str("back", "Back", "Zurückspringen")
	txtForward    = str("forward", "Forward", "Vorspringen")
	txtMute       = str("mute", "Mute", "Stummschalten")
	txtUnmute     = str("unmute", "Unmute", "Ton an")
	txtClose      = str("close", "Close", "Schließen")
	txtAudioTrack = str("audio-track", "Audio track", "Tonspur")
	txtPosition   = str("position", "Position", "Wiedergabeposition")
	txtVolume     = str("volume", "Volume", "Lautstärke")
)

// The menu of the audio tracks: its header and the names of tracks without
// a title.
var (
	txtAudio    = str("audio", "Audio", "Audio")
	txtMono     = str("channels.mono", "Mono", "Mono")
	txtStereo   = str("channels.stereo", "Stereo", "Stereo")
	txtChannels = qstr("channels",
		i18n.Quantities{One: "1 channel", Other: "{n} channels"},
		i18n.Quantities{One: "1 Kanal", Other: "{n} Kanäle"})
	txtTrack = vstr("track", "Track {n}", "Tonspur {n}")
)

// tr is h in the language of the device.
func tr(h i18n.StrHnd) string { return h.Get(ui.Texts()) }
