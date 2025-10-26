package constants

// We log the errors properly, and report the codes to the clients. This way, we avoid leaking sensitive information.

const (
	MessageStateActive   = "Active"
	MessageStateArchived = "Archived"

	ErrCodeInvalidJSON        = "ERR_001"
	ErrCodeMissingMessageData = "ERR_002"
	ErrCodeMissingCreatedBy   = "ERR_003"
	ErrCodeCreateFailed       = "ERR_004"
	ErrCodeMissingID          = "ERR_005"
	ErrCodeNotFound           = "ERR_006"
	ErrCodeGetFailed          = "ERR_007"
	ErrCodeUpdateFailed       = "ERR_008"
	ErrCodeMissingUpdatedBy   = "ERR_009"
	ErrCodeMissingTag         = "ERR_010"
	ErrCodeGetByTagFailed     = "ERR_011"
	ErrCodeMissingUserHeader  = "ERR_012"
	ErrCodeDeleteFailed       = "ERR_013"
	ErrCodeListFailed         = "ERR_014"
)
