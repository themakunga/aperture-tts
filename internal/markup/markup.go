package markup

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

// Segment is either speech or a timed pause.
type Segment struct {
	Text   string
	Pause  time.Duration
	Rate   float64
	Volume float64
}

type style struct{ rate, volume float64 }

// Parse accepts plain text or a small, explicitly validated SSML subset.
func Parse(input string) ([]Segment, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("text is empty")
	}
	if !strings.HasPrefix(input, "<") {
		return []Segment{{Text: input, Rate: 1, Volume: 1}}, nil
	}
	decoder := xml.NewDecoder(strings.NewReader(input))
	styles := []style{{1, 1}}
	var tags []string
	var segments []Segment
	var totalPause time.Duration
	rootSeen := false
	rootClosed := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("invalid SSML: %w", err)
		}
		switch t := token.(type) {
		case xml.StartElement:
			if len(tags) >= 32 || len(segments) >= 512 {
				return nil, fmt.Errorf("SSML is too complex")
			}
			if t.Name.Space != "" {
				return nil, fmt.Errorf("SSML namespaces are not supported")
			}
			name := t.Name.Local
			if len(tags) == 0 {
				if rootSeen || name != "speak" {
					return nil, fmt.Errorf("SSML must have one <speak> root")
				}
				rootSeen = true
			} else if tags[len(tags)-1] == "break" {
				return nil, fmt.Errorf("<break> cannot contain elements")
			}
			current := styles[len(styles)-1]
			switch name {
			case "speak":
				if len(tags) != 0 || len(t.Attr) != 0 {
					return nil, fmt.Errorf("unsupported <speak> attributes or nesting")
				}
			case "break":
				if len(t.Attr) != 1 || t.Attr[0].Name.Local != "time" {
					return nil, fmt.Errorf("<break> requires a time attribute")
				}
				d, err := time.ParseDuration(t.Attr[0].Value)
				if err != nil || d < 0 || d > 10*time.Second {
					return nil, fmt.Errorf("break time must be between 0s and 10s")
				}
				totalPause += d
				if totalPause > time.Minute {
					return nil, fmt.Errorf("total pause time exceeds one minute")
				}
				segments = append(segments, Segment{Pause: d})
			case "emphasis":
				if len(t.Attr) > 1 {
					return nil, fmt.Errorf("unsupported emphasis attributes")
				}
				level := "moderate"
				if len(t.Attr) == 1 {
					if t.Attr[0].Name.Local != "level" {
						return nil, fmt.Errorf("unsupported emphasis attribute")
					}
					level = t.Attr[0].Value
				}
				switch level {
				case "strong":
					current.volume *= 1.3
					current.rate *= 0.9
				case "moderate":
					current.volume *= 1.15
				case "reduced":
					current.volume *= 0.85
				default:
					return nil, fmt.Errorf("unsupported emphasis level %q", level)
				}
			case "prosody":
				if len(t.Attr) != 1 || t.Attr[0].Name.Local != "rate" {
					return nil, fmt.Errorf("<prosody> requires a rate attribute")
				}
				rate := strings.TrimSuffix(t.Attr[0].Value, "%")
				if rate == t.Attr[0].Value {
					return nil, fmt.Errorf("prosody rate must be a percentage")
				}
				value, err := strconv.ParseFloat(rate, 64)
				if err != nil || math.IsNaN(value) || value < 50 || value > 200 {
					return nil, fmt.Errorf("prosody rate must be between 50%% and 200%%")
				}
				current.rate *= value / 100
			default:
				return nil, fmt.Errorf("unsupported SSML element <%s>", name)
			}
			if current.rate < 0.5 || current.rate > 2 || current.volume > 2 {
				return nil, fmt.Errorf("nested SSML exceeds supported range")
			}
			tags = append(tags, name)
			styles = append(styles, current)
		case xml.EndElement:
			if len(tags) == 0 {
				return nil, fmt.Errorf("unexpected closing tag")
			}
			if t.Name.Local == "speak" {
				rootClosed = true
			}
			tags = tags[:len(tags)-1]
			styles = styles[:len(styles)-1]
		case xml.CharData:
			text := string(t)
			if len(tags) == 0 {
				if strings.TrimSpace(text) != "" {
					return nil, fmt.Errorf("text outside <speak>")
				}
				continue
			}
			if tags[len(tags)-1] == "break" && strings.TrimSpace(text) != "" {
				return nil, fmt.Errorf("<break> cannot contain text")
			}
			if strings.TrimSpace(text) != "" {
				current := styles[len(styles)-1]
				segments = append(segments, Segment{Text: text, Rate: current.rate, Volume: current.volume})
			}
		case xml.ProcInst, xml.Directive:
			return nil, fmt.Errorf("SSML declarations are not supported")
		}
	}
	if !rootSeen || !rootClosed || len(segments) == 0 {
		return nil, fmt.Errorf("SSML has no speech or pauses")
	}
	return segments, nil
}
