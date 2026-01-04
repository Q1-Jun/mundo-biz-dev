package es_dto

type CreateIndexReq struct {
	IndexName string `json:"index_name"`
}

type CreateDocumentReq struct {
	IndexName string `json:"index_name"`
	//DocId     string `json:"doc_id"`
	Body struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	} `json:"body"`
}

type GetDocumentReq struct {
	IndexName string `json:"index_name" form:"index_name"`
	DocId     string `json:"doc_id" form:"doc_id"`
}

type UpdateDocumentReq struct {
	IndexName string `json:"index_name"`
	DocId     string `json:"doc_id"`
	Body      struct {
		Doc struct {
			Content string `json:"content"`
		} `json:"doc"`
	} `json:"body"`
}
type CertExamReq struct {
	QuestionPostID string `json:"question_post_id"`
	Subject        string `json:"subject"`
	Semester       string `json:"semester"`
	Term           string `json:"term"` //mid or en-sg
	Num            string `json:"num"`  //题号
}
