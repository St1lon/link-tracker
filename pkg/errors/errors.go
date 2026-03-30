package errors

var ErrAddLinkAlreadyExists = New("AddLink", "link already exists")
var ErrRegisterChatAlreadyExists = New("RegisterChat", "chat already registered")
var ErrUnregisterChatDoesntExist = New("UnregisterChat", "chat does not exist")
var ErrLinkNotFound = New("RemoveLink", "link not found")
var ErrRemoveLinkDoesntExistOnChat = New("RemoveLink", "link does not exist for this chat")
var ErrInvalidURL = New("AddLink", "invalid or unsupported url")
var ErrChatNotFound = New("Chat", "chat not found")
