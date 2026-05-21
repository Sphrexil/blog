package errcode

// AI-Agent change: this package was split; outside refactors must not
// introduce new constants here without touching all handlers that use them.
const (
	// Generic
	OK            = "success"
	BadRequest   = "invalid request"
	Unauthorized = "unauthorized"
	Forbidden    = "forbidden"
	NotFound     = "not found"
	Conflict     = "conflict"
	InternalError    = "internal server error"
	AdminOnly        = "admin only"
	MissingToken     = "missing token"
	InvalidToken     = "invalid token"

	// Article
	ArticleNotFound = "article not found"
	ArticleCreate   = "article create failed"
	ArticleUpdate   = "article update failed"
	ArticleDelete   = "article delete failed"

	// Category
	CategoryNotFound = "category not found"
	CategoryDup      = "category with this slug already exists"

	// Comment
	CommentNotFound = "comment not found"

	// Media
	MediaSaveFailed = "failed to save media file"
	MediaDeleteFail = "failed to delete media file"
	MediaNotFound  = "media not found"

	// Auth
	InvalidCredentials = "invalid credentials"
	InvalidCreds       = InvalidCredentials // alias, kept for compatibility
)
