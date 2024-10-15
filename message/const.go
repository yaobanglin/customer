package message

const (
	InitType = iota
	CheckEnvType
	HookType
	ChatType
	FindFriendType
	FriendListType
	SelfInfoType
	MsgClearType
	ChatRoomMembersType
	AckType
	ConfigType
)

const (
	ChatTextType   = iota + 1
	ChatImgType    = 3
	ChatSystemType = 10000
)

var ChatMsgRegexps = []string{
	`^[\+]`,
	`^[\-]`,
	`^[\/]`,
	`^([a-zA-Z0-9\s\-\\n]{10,})\s+([\d]+\.*[\d]*[A-Z\-a-z]+)\s+#([0-9a-zA-Z]{6})`,
}
