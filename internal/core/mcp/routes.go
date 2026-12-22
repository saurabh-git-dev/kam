package mcp

import (
	"kam/internal/core/base"
	"kam/internal/core/spec"
)

// PublicRoutes are where the bytes of an agent's upload go and where it fetches a file, with the token in the address.
func (s Handlers) PublicRoutes(router *spec.Group) {
	router.POST(UploadPath+":token", s.TakeUpload).Says("Takes the one file that an agent asked this address for").ReadsRaw("application/octet-stream").Returns(201, base.Uploaded{}).Problems(400, 403, 404, 503).Is(base.AnyOrigin)
	router.GET(DownloadPath+":token", s.GiveDownload).Says("Gives the one file that an agent asked this address for").Raw(200, "application/octet-stream").Problems(403, 404, 502, 503).Is(base.AnyOrigin)
}

func (s Handlers) Routes(route *spec.Group) {
	// JSON-RPC 2.0 in MCP's Streamable HTTP form, answered with JSON only. Errors of the protocol are its own envelope.
	route.POST("", s.AnswerMCP).Reads(RPCRequest{}).ReturnsOneOf(200, RPCAnswer{}, RPCFailure{}).Returns(202, nil).Returns(400, RPCFailure{}).Returns(413, RPCFailure{}).
		Says("Answers one MCP request (JSON-RPC 2.0)").Is(base.AnyOrigin)
	route.GET("", RefuseMCP).Refuses(405).Is(base.AnyOrigin)
	route.DELETE("", RefuseMCP).Refuses(405).Named("refuseMCPDelete").Is(base.AnyOrigin)
}
