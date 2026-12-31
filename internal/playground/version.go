package playground

// Version is the playground release version. It is reported by the /health
// endpoint and by "playground --version". Release builds may override it with
//
//	-ldflags "-X github.com/xdevplatform/playground/internal/playground.Version=<version>"
var Version = "1.2.2"
