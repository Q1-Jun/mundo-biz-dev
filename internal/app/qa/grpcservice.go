package qa

import (
	"context"
	"encoding/json"
	"strconv"

	"time"

	pb "github.com/trancecho/mundo-proto-sdk/timerme_pb"
	"github.com/yuuki798/TimerMe3/internal/app/user/user_entity"
	"github.com/yuuki798/TimerMe3/internal/i"
	"github.com/yuuki798/TimerMe3/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type GrpcService struct {
	pb.UnimplementedQAServiceServer
	Db *gorm.DB
}

func (s *GrpcService) CreateQuestion(ctx context.Context, request *pb.CreateQuestionRequest) (*pb.CreateQuestionResponse, error) {
	var QuestionPost model.QuestionPost
	QuestionPost.Title = request.Title
	QuestionPost.Content = request.Content
	QuestionPost.Uid = uint(request.Uid)
	if err := s.Db.Create(&QuestionPost).Error; err != nil {
		return nil, err
	}
	i.FeishuClientGlobal.SendAuditEvent(model.FeishuAuditEvent{
		Type: "question",
		Url:  "https://mundo.trancecho.top/qanda/" + strconv.Itoa(int(QuestionPost.ID)),
		Content: func() string {
			content, _ := json.Marshal(QuestionPost)
			return string(content)
		}(),
		Title: "帖子发布审核",
		Id:    strconv.Itoa(int(QuestionPost.ID)),
	})
	return &pb.CreateQuestionResponse{
		QuestionId: uint64(QuestionPost.ID),
	}, nil
}

func (s *GrpcService) ListQuestionIds(ctx context.Context, request *pb.ListQuestionIdsRequest) (*pb.ListQuestionIdsResponse, error) {
	var questionPosts []model.QuestionPost
	if err := s.Db.Where("uid = ?", request.Uid).Find(&questionPosts).Error; err != nil {
		return nil, err
	}

	var questionIds []uint64
	for _, post := range questionPosts {
		questionIds = append(questionIds, uint64(post.ID))
	}

	return &pb.ListQuestionIdsResponse{
		QuestionIds: questionIds,
	}, nil
}

func (s *GrpcService) CreateAnswer(ctx context.Context, request *pb.CreateAnswerRequest) (*pb.CreateAnswerResponse, error) {
	var answer model.Answer
	answer.QuestionPostID = int(request.QuestionId)
	answer.Content = request.Content
	// Here we assume uid is passed via context, but for now we'll hardcode it for compilation.
	// In a real-world scenario, you'd extract it from gRPC metadata.
	uid, _ := ctx.Value("uid").(uint)
	answer.Uid = uid
	answer.Status = "pending"

	if err := s.Db.Create(&answer).Error; err != nil {
		return nil, err
	}
	return &pb.CreateAnswerResponse{
		AnswerId: uint64(answer.ID),
	}, nil
}

func (s *GrpcService) CreateUser(ctx context.Context, request *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	var user user_entity.MundoUser
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = string(hashedPassword)
	user.Username = request.Username
	user.Role = "user"
	user.Valid = true
	user.LastLogin = time.Now()

	if err := s.Db.Create(&user).Error; err != nil {
		return nil, err
	}

	return &pb.CreateUserResponse{
		UserId: uint64(user.ID),
	}, nil
}

func (s *GrpcService) GetQuestion(ctx context.Context, request *pb.GetQuestionRequest) (*pb.GetQuestionResponse, error) {
	var questionPost model.QuestionPost
	if err := s.Db.First(&questionPost, request.QuestionId).Error; err != nil {
		return nil, err
	}

	var answers []model.Answer
	if err := s.Db.Where("question_post_id = ? AND status = ?", questionPost.ID, "approved").Find(&answers).Error; err != nil {
		return nil, err
	}

	var answerContents []string
	for _, answer := range answers {
		answerContents = append(answerContents, answer.Content)
	}

	var tags []string
	if err := json.Unmarshal(questionPost.Tags, &tags); err != nil {
		// If tags are not valid json, we can choose to ignore or return an error.
		// For now, we'll ignore and return an empty tag list.
		tags = []string{}
	}

	return &pb.GetQuestionResponse{
		Title:   questionPost.Title,
		Content: questionPost.Content,
		Tags:    tags,
		Uid:     uint64(questionPost.Uid),
		Answers: answerContents,
	}, nil

}

var _ pb.QAServiceServer = (*GrpcService)(nil)
