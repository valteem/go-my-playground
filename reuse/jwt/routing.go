package jwt

import (
	"strings"
)

// HeaderJWTClaim is the special header for routing based on JWT claims
const HeaderJWTClaim = "@request.auth.claims"

type Separator int

const (
	Dot Separator = iota
	Square
)

type RoutingClaim struct {
	Match     bool
	Separator Separator
	Claims    []string
}

func ToRoutingClaim(headerName string) RoutingClaim {
	rc := RoutingClaim{}
	if !strings.HasPrefix(headerName, HeaderJWTClaim) {
		return rc
	}

	name := headerName[len(HeaderJWTClaim):]
	if strings.HasPrefix(headerName, ".") && len(name) > 1 {
		rc.Match = true
		rc.Separator = Dot
		rc.Claims = strings.Split(name[1:], ".")
	} else if strings.HasPrefix(headerName, "[") && strings.HasSuffix(headerName, "]") && len(name) > 2 {
		rc.Match = true
		rc.Separator = Square
		rc.Claims = strings.Split(name[1:len(name)-1], "][")
	}

	return rc
}
