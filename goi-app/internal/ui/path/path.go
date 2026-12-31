package path

import "net/url"

const (
	ServerSelection  = "/server-selection"
	ProfileSelection = "/profile-selection"
	ProfileCreation  = "/profile-creation"
	Home             = "/"
	Shows            = "/shows"
	Movies           = "/movies"
	Collections      = "/collections"
)

func WithID(base, id string) string { return base + "/" + url.PathEscape(id) }
