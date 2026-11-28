package sequences

import (
	"context"

	"github.com/outlet-sh/outlet/internal/access"
	"github.com/outlet-sh/outlet/internal/errorx"
	"github.com/outlet-sh/outlet/internal/logic/admin/translations"
	"github.com/outlet-sh/outlet/internal/services/email"
	"github.com/outlet-sh/outlet/internal/svc"
	"github.com/outlet-sh/outlet/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStepTranslationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetStepTranslationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStepTranslationLogic {
	return &GetStepTranslationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStepTranslationLogic) GetStepTranslation(req *types.TranslationRequest) (resp *types.TranslationInfo, err error) {
	if _, err := access.RequireOwner(l.ctx, l.svcCtx.DB, access.Template, req.Id, access.Member); err != nil {
		return nil, err
	}
	step, err := l.svcCtx.DB.GetTemplateByID(l.ctx, req.Id)
	if err != nil {
		return nil, errorx.NewNotFoundError("template not found")
	}
	master := email.StepContent(step)
	return translations.Get(l.ctx, l.svcCtx.DB, email.StepTranslation, req.Id, req.Language, master)
}
