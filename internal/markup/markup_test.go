package markup

import (
	"strings"
	"testing"
	"time"
)

func TestParseSpeechAndSSML(t *testing.T) {
	plain, err := Parse("Hola, mundo.")
	if err != nil || len(plain) != 1 || plain[0].Text != "Hola, mundo." {
		t.Fatalf("plain: %#v, %v", plain, err)
	}
	parts, err := Parse(`<speak>Hola.<break time="500ms"/><emphasis level="strong">Ahora.</emphasis><prosody rate="80%">Despacio.</prosody></speak>`)
	if err != nil || len(parts) != 4 {
		t.Fatalf("SSML: %#v, %v", parts, err)
	}
	if parts[1].Pause != 500*time.Millisecond || parts[2].Rate != .9 || parts[2].Volume != 1.3 || parts[3].Rate != .8 {
		t.Fatalf("unexpected segments: %#v", parts)
	}
}

func TestRejectUnsupportedSSML(t *testing.T) {
	for _, input := range []string{"", `<speak><voice name="test">Hi</voice></speak>`, `<speak><break time="20s"/></speak>`, `<speak><prosody rate="fast">Hi</prosody></speak>`, `<speak>Hi</speak>outside`, `<speak><break time="1s">bad</break></speak>`} {
		if _, err := Parse(input); err == nil {
			t.Errorf("expected error for %q", input)
		}
	}
}

func TestShorthand(t *testing.T) {
	parts, err := Parse("Hello...(500)(enojada)Stop.(feliz)Hello!(sarcástico)Of course.(neutral)Done.")
	if err != nil || len(parts) != 6 {
		t.Fatalf("segments: %#v, %v", parts, err)
	}
	if parts[1].Pause != 500*time.Millisecond || parts[2].Rate != 1.1 || parts[2].Volume != 1.3 || parts[3].Rate != 1.15 || parts[4].Rate != .9 || parts[5].Rate != 1 {
		t.Fatalf("unexpected shorthand: %#v", parts)
	}
	plain, err := Parse("Wait... (this is ordinary text)")
	if err != nil || len(plain) != 1 || plain[0].Text != "Wait... (this is ordinary text)" {
		t.Fatalf("ordinary text changed: %#v, %v", plain, err)
	}
	for _, input := range []string{"...(10001)", "...(99999999999999999999999)", strings.Repeat("...(10000)", 7)} {
		if _, err := Parse(input); err == nil {
			t.Errorf("expected invalid pause error for %q", input)
		}
	}
}
