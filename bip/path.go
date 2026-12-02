package bip

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrInvalidPath   = errors.New("invalid derivation path")
	ErrEmptyPath     = errors.New("empty path")
	ErrInvalidPrefix = errors.New("path must start with 'm/'")

	ErrPurposeInvalid  = errors.New("invalid purpose")
	ErrCoinTypeInvalid = errors.New("invalid coin type")
	ErrAccountInvalid  = errors.New("invalid account")
	ErrChangeInvalid   = errors.New("invalid change, must be 0 or 1")
	ErrIndexInvalid    = errors.New("invalid index")
)

const MaxPathDepth = 5

type Path struct {
	purpose  uint32
	coinType uint32
	account  uint32
	change   uint32
	index    uint32

	hasChange bool
	hasIndex  bool
}

//
// Constructors
//

func NewPath(purpose, coinType, account uint32) Path {
	var path Path
	path.purpose = purpose
	path.coinType = coinType
	path.account = account

	return path
}

//
// Methods
//

func (p Path) Purpose() uint32        { return p.purpose }
func (p Path) IsBIP44() bool          { return p.purpose == 44 }
func (p Path) IsBIP49() bool          { return p.purpose == 49 }
func (p Path) IsBIP84() bool          { return p.purpose == 84 }
func (p Path) IsBIP86() bool          { return p.purpose == 86 }
func (p Path) CoinType() uint32       { return p.coinType }
func (p Path) Account() uint32        { return p.account }
func (p Path) HasChange() bool        { return p.hasChange }
func (p Path) HasIndex() bool         { return p.hasIndex }
func (p Path) Change() (uint32, bool) { return p.change, p.hasChange }
func (p Path) Index() (uint32, bool)  { return p.index, p.hasIndex }
func (p Path) SetChange(v uint32) Path {
	p.change = v
	p.hasChange = true

	return p
}
func (p Path) SetIndex(v uint32) Path {
	if !p.hasChange {
		p = p.SetChange(0)
	}
	p.index = v
	p.hasIndex = true

	return p
}

func (p Path) Depth() int {
	depth := 3
	if p.HasChange() {
		depth++
	}
	if p.HasIndex() {
		depth++
	}

	return depth
}

func (p Path) IsAccount() bool { return p.Depth() == 3 }
func (p Path) IsChange() bool  { return p.Depth() == 4 }
func (p Path) IsAddress() bool { return p.Depth() == 5 }

func (p Path) String() string {
	const mustPrefix = "m/%d'/%d'/%d'"

	switch {
	case p.hasChange && p.hasIndex:
		return fmt.Sprintf(mustPrefix+"/%d/%d", p.purpose, p.coinType, p.account, p.change, p.index)
	case p.hasChange:
		return fmt.Sprintf(mustPrefix+"/%d", p.purpose, p.coinType, p.account, p.change)
	default:
		return fmt.Sprintf(mustPrefix, p.purpose, p.coinType, p.account)
	}
}

//
// Parser
//

// ParsePath
//
//nolint:revive // modifies-parameter:
func ParsePath(s string) (Path, error) {
	var path Path
	s = strings.TrimSpace(s)
	if s == "" {
		return path, ErrEmptyPath
	}
	if !strings.HasPrefix(s, "m/") {
		return path, ErrInvalidPrefix
	}

	parts := strings.Split(s[2:], "/")
	lenParts := len(parts)
	if lenParts < 3 || lenParts > MaxPathDepth {
		return path, ErrInvalidPath
	}

	var ok bool
	if path.purpose, ok = parseHardened(parts[0]); !ok {
		return path, ErrPurposeInvalid
	}
	if path.coinType, ok = parseHardened(parts[1]); !ok {
		return path, ErrCoinTypeInvalid
	}
	if path.account, ok = parseHardened(parts[2]); !ok {
		return path, ErrAccountInvalid
	}

	if lenParts >= 4 {
		if path.change, ok = parseNonHardened(parts[3]); !ok || path.change > 1 {
			return path, ErrChangeInvalid
		}
		path.hasChange = true
	}

	if lenParts == 5 {
		if path.index, ok = parseNonHardened(parts[4]); !ok {
			return path, ErrIndexInvalid
		}
		path.hasIndex = true
	}

	return path, nil
}

func parseHardened(part string) (uint32, bool) {
	if !strings.HasSuffix(part, "'") {
		return 0, false
	}
	part = strings.TrimSuffix(part, "'") //nolint:revive // modifies-parameter:
	v, err := strconv.ParseUint(part, 10, 32)
	if err != nil {
		return 0, false
	}

	return uint32(v), true
}

func parseNonHardened(part string) (uint32, bool) {
	if strings.HasSuffix(part, "'") {
		return 0, false
	}
	v, err := strconv.ParseUint(part, 10, 32)
	if err != nil {
		return 0, false
	}

	return uint32(v), true
}
