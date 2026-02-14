package errhandling

// ErrorLogger is used to log errors with level and context.
// Compatible with agents.Logger (Info/Error/Debug/Warn).
type ErrorLogger interface {
	Error(msg string, keyvals ...any)
	Warn(msg string, keyvals ...any)
	Info(msg string, keyvals ...any)
	Debug(msg string, keyvals ...any)
}

// LogError logs err with the appropriate level based on Kind and includes code/message.
func LogError(logger ErrorLogger, err error, keyvals ...any) {
	if err == nil || logger == nil {
		return
	}
	kind := KindOf(err)
	msg := err.Error()
	clientMsg := ClientMessage(err)
	args := make([]any, 0, 6+len(keyvals))
	args = append(args, "error_kind", string(kind), "message", msg, "client_message", clientMsg)
	args = append(args, keyvals...)
	switch kind {
	case KindValidation, KindNotFound, KindConflict, KindUnauthorized:
		logger.Warn("request_error: "+msg, args...)
	case KindTimeout, KindUnavailable, KindRateLimit:
		logger.Error("transient_error: "+msg, args...)
	default:
		logger.Error("internal_error: "+msg, args...)
	}
}
