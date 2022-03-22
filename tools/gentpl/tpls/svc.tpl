package {{.modulename}}

import (
	"context"
	hello_pb "{{.name}}/api/{{.modulename}}"
)

type {{.modulenameCamel}}Service struct{}

func (s *{{.modulenameCamel}}Service) CreateArticle(ctx context.Context, a *hello_pb.Article) (resp *hello_pb.Article, err error) {
	return
}

func (s *{{.modulenameCamel}}Service) GetArticles(ctx context.Context, req *hello_pb.GetArticlesReq) (resp *hello_pb.GetArticlesResp, err error) {
	return
}
