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
)

const (
	ChatTextType   = iota + 1
	ChatImgType    = 3
	ChatSystemType = 10000
)
