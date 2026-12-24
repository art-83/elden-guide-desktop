package contracts

import "context"

type LocationProvider interface {
	SteamRoots(context.Context) []string
	SaveRoots(libraries []string) []string
}
