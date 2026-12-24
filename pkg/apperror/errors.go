package apperror

import "errors"

var (
	ErrEmailExists          = errors.New("email already registered")
	ErrInvalidCredentials   = errors.New("invalid email or password")
	ErrInvalidToken         = errors.New("invalid or expired token")
	ErrEmailNotVerified     = errors.New("email not verified")
	ErrInvalidOTP           = errors.New("invalid or expired otp")
	ErrOTPMaxAttempts       = errors.New("too many invalid otp attempts, please request a new otp")
	ErrOTPCooldown          = errors.New("please wait before requesting another otp")
	ErrRateLimitExceeded    = errors.New("too many requests")
	ErrOrgNameTaken         = errors.New("organization name already taken")
	ErrInvalidOrgName       = errors.New("organization name must contain letters or numbers")
	ErrForbidden            = errors.New("you do not have permission to perform this action")
	ErrAppNameTaken         = errors.New("application name already exists in this environment")
	ErrOrgNotFound          = errors.New("organization not found")
	ErrAppNotFound          = errors.New("application not found")
	ErrAPIKeyNotFound       = errors.New("api key not found or already revoked")
	ErrEndpointURLExists    = errors.New("webhook endpoint url already registered for this application")
	ErrInvalidEndpointURL   = errors.New("invalid or unsafe webhook endpoint url")
	ErrEndpointNotFound     = errors.New("webhook endpoint not found")
	ErrInvalidPayload       = errors.New("payload must be a valid json object")
	ErrMemberNotFound       = errors.New("member not found")
	ErrCannotChangeOwner    = errors.New("owner cannot be changed or removed")
	ErrSubscriptionExists   = errors.New("subscription already exists for this endpoint and event type")
	ErrSubscriptionNotFound = errors.New("subscription not found")
)

var (
	ErrDLQNotFound         = errors.New("dead letter entry not found")
	ErrDLQAlreadyRecovered = errors.New("dead letter entry already recovered or requeued")
	ErrEndpointInactive    = errors.New("webhook endpoint is disabled")
)

var (
	ErrInviteNotFound = errors.New("invite not found")
	ErrInvalidInvite  = errors.New("invalid or expired invite")
	ErrAlreadyMember  = errors.New("user is already a member of this organization")
)
