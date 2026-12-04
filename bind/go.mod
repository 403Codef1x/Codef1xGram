module github.com/codef1x/Codef1xGram/bind

go 1.23

require (
	github.com/codef1x/Codef1xGram/core v0.0.0
	github.com/codef1x/Codef1xGram/runtime/xray v0.0.0
)

replace github.com/codef1x/Codef1xGram/core => ../core

replace github.com/codef1x/Codef1xGram/runtime/xray => ../runtime/xray
