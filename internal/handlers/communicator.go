package handlers

import (
	"context"

	pb "github.com/ssg/ssg-communicator/internal/pb"
	"github.com/ssg/ssg-communicator/internal/services"
)

type CommunicatorServer struct {
	pb.UnimplementedCommunicatorServer
	emailService *services.EmailService
}

func NewCommunicatorServer(emailService *services.EmailService) *CommunicatorServer {
	return &CommunicatorServer{
		emailService: emailService,
	}
}

func (s *CommunicatorServer) SendEmail(ctx context.Context, req *pb.SendEmailRequest) (*pb.SendEmailResponse, error) {
	isHTML := req.Type == pb.EmailType_EMAIL_TYPE_HTML

	messageID, err := s.emailService.SendEmail(req.To, req.Subject, req.Body, isHTML)
	if err != nil {
		return &pb.SendEmailResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.SendEmailResponse{
		Success:   true,
		Message:   "Email sent successfully",
		MessageId: messageID,
	}, nil
}
