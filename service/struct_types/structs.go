package struct_types

type User struct {
	User_Id   int64  `json:"User_Id"`
	Username  string `json:"Username"`
	Photo_url string `json:"Photo_url"`
}

type Chat struct {
	Chat_Id    int64      `json:"Chat_Id"`
	Chat_Type  string     `json:"Chat_Type"`
	Chat_Name  string     `json:"Chat_Name"`
	Group_Icon string     `json:"Group_Icon"`
	Created_At string     `json:"Created_At"`
	Members    []int64    `json:"Members"`
	Messages   []*Message `json:"Messages"`
}

type Message struct {
	Message_Id   int64  `json:"Message_Id"`
	Chat_Id      int64  `json:"Chat_Id"`
	Sender       string `json:"Sender"`
	Photo_url    string `json:"Photo_url"`
	Content      string `json:"Content"`
	File_Content string `json:"File_Content"`
	Content_Type string `json:"Content_Type"`
	// Reply fields (optional)
	Reply_To_Message_Id   *int64      `json:"Reply_To_Message_Id,omitempty"`
	Reply_To_Content      *string     `json:"Reply_To_Content,omitempty"`
	Reply_To_Content_Type *string     `json:"Reply_To_Content_Type,omitempty"`
	Reply_To_Sender       *string     `json:"Reply_To_Sender,omitempty"`
	Sent_At               string      `json:"Sent_At"`
	Status                string      `json:"Status"`
	Is_Forwarded          bool        `json:"Is_Forwarded"`
	Reactions             []*Reaction `json:"Reactions"`
	IsForwarded           bool        `json:"IsForwarded"`
}

type Reaction struct {
	Username    string `json:"Username"`
	Emoji       string `json:"Emoji"`
	Reaction_Id int64  `json:"Reaction_Id"`
	Message_Id  int64  `json:"Message_Id"`
}

type ChatPreview struct {
	Chat_Id      int64  `json:"Chat_Id"`
	Chat_Name    string `json:"Chat_Name"`
	Photo_url    string `json:"Photo_url"`
	Last_Message string `json:"LastMessage"`
	Sender       string `json:"Sender"`
	Last_Sent_At string `json:"LastSentAt"`
	Content_Type string `json:"ContentType"`
	Chat_Type    string `json:"Chat_Type"`
}
