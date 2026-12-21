package glados

import (
	"encoding/binary"
	"fmt"
	"os"
	"unicode/utf8"
)

// readDictionary supports only the data-only pickle opcodes used by the
// upstream dictionaries. It never executes pickle globals or constructors.
func readDictionary(path string) (map[any]any, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > 20<<20 {
		return nil, fmt.Errorf("dictionary is too large")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var stack []any
	type marker struct{}
	for pos := 0; pos < len(data); {
		op := data[pos]
		pos++
		switch op {
		case 0x80: // PROTO
			if pos >= len(data) || data[pos] != 4 {
				return nil, fmt.Errorf("unsupported pickle protocol")
			}
			pos++
		case 0x95: // FRAME
			if len(data)-pos < 8 {
				return nil, fmt.Errorf("truncated pickle frame")
			}
			size := binary.LittleEndian.Uint64(data[pos : pos+8])
			pos += 8
			if size > uint64(len(data)-pos) {
				return nil, fmt.Errorf("invalid pickle frame")
			}
		case '}':
			stack = append(stack, make(map[any]any))
		case ']':
			list := []any{}
			stack = append(stack, &list)
		case '(':
			stack = append(stack, marker{})
		case 0x94: // MEMOIZE; these dictionaries contain no memo references.
		case 0x8c: // SHORT_BINUNICODE
			if pos >= len(data) {
				return nil, fmt.Errorf("truncated pickle string")
			}
			n := int(data[pos])
			pos++
			if n > len(data)-pos || !utf8.Valid(data[pos:pos+n]) {
				return nil, fmt.Errorf("invalid pickle string")
			}
			stack = append(stack, string(data[pos:pos+n]))
			pos += n
		case 'K':
			if pos >= len(data) {
				return nil, fmt.Errorf("truncated pickle integer")
			}
			stack = append(stack, int64(data[pos]))
			pos++
		case 'a':
			if len(stack) < 2 {
				return nil, fmt.Errorf("invalid pickle append")
			}
			list, ok := stack[len(stack)-2].(*[]any)
			if !ok {
				return nil, fmt.Errorf("invalid pickle list")
			}
			*list = append(*list, stack[len(stack)-1])
			stack = stack[:len(stack)-1]
		case 'u':
			mark := len(stack) - 1
			for mark >= 0 {
				if _, ok := stack[mark].(marker); ok {
					break
				}
				mark--
			}
			if mark < 1 || (len(stack)-mark-1)%2 != 0 {
				return nil, fmt.Errorf("invalid pickle dictionary")
			}
			dict, ok := stack[mark-1].(map[any]any)
			if !ok {
				return nil, fmt.Errorf("invalid pickle dictionary")
			}
			for i := mark + 1; i < len(stack); i += 2 {
				switch stack[i].(type) {
				case string, int64:
				default:
					return nil, fmt.Errorf("unsupported pickle key")
				}
				dict[stack[i]] = stack[i+1]
			}
			stack = stack[:mark]
		case '.':
			if len(stack) != 1 || pos != len(data) {
				return nil, fmt.Errorf("invalid pickle ending")
			}
			dict, ok := stack[0].(map[any]any)
			if !ok {
				return nil, fmt.Errorf("pickle is not a dictionary")
			}
			return dict, nil
		default:
			return nil, fmt.Errorf("unsupported pickle opcode 0x%02x", op)
		}
		if len(stack) > 10000 {
			return nil, fmt.Errorf("pickle stack is too large")
		}
	}
	return nil, fmt.Errorf("incomplete pickle")
}

func stringDictionary(raw map[any]any) (map[string]string, error) {
	result := make(map[string]string, len(raw))
	for k, v := range raw {
		key, ok := k.(string)
		if !ok {
			return nil, fmt.Errorf("invalid string key")
		}
		value, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("invalid string value")
		}
		result[key] = value
	}
	return result, nil
}
