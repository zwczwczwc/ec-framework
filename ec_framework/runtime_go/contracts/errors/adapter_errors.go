package errors

type AdapterErrorType string

const (
	AdapterErrorAuthError           AdapterErrorType = "auth_error"
	AdapterErrorTransportError      AdapterErrorType = "transport_error"
	AdapterErrorTimeout             AdapterErrorType = "timeout"
	AdapterErrorCapacityError       AdapterErrorType = "capacity_error"
	AdapterErrorInvalidRequest      AdapterErrorType = "invalid_request"
	AdapterErrorInternalNodeError   AdapterErrorType = "internal_node_error"
	AdapterErrorUnsupportedOperation AdapterErrorType = "unsupported_operation"
)
