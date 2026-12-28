package errors

import "fmt"

type Error interface {
	error
	IsNotFound() bool
	IsServerNameInvalid() bool
	GetInternalError() error
}

type mcpErrorImpl struct {
	notFound          bool
	serverNameInvalid bool
	message           string
	internal          error
}

func NotFoundById(mcpId int) Error {
	return &mcpErrorImpl{
		notFound: true,
		message:  fmt.Sprintf("Mcp [%d] not found", mcpId),
	}
}

func ServerNameInvalid(serverName string) Error {
	return &mcpErrorImpl{
		serverNameInvalid: true,
		message:           fmt.Sprintf("MCP server name [%s] must match /^[a-z0-9-]{1,32}$/", serverName),
	}
}

func Internal(err error) Error {
	if err == nil {
		return nil
	}

	return &mcpErrorImpl{internal: err}
}

func (e *mcpErrorImpl) IsNotFound() bool {
	return e.notFound
}

func (e *mcpErrorImpl) IsServerNameInvalid() bool {
	return e.serverNameInvalid
}

func (e *mcpErrorImpl) GetInternalError() error {
	return e.internal
}

func (e *mcpErrorImpl) Error() string {
	if e.message != "" {
		return e.message
	}

	if e.internal != nil {
		return "mcp: internal error: " + e.internal.Error()
	}

	return "mcp: unknown error"
}
