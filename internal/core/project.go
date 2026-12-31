package core

type ProjectType string

const (
	ServerOnly   ProjectType = "server"
	FrontendOnly ProjectType = "frontend"
	FullApp      ProjectType = "app"
)

type Project struct {
	Name string
	Type ProjectType
}
