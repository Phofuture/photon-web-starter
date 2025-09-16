package webStarter

import (
	"github.com/Phofuture/photon-core-starter/core"
	"github.com/Phofuture/photon-web-starter/server"
)

func init() {
	core.RegisterAddModule(server.RunServer)
	core.RegisterShutdownAddModule(server.ShutdownServer)
}
