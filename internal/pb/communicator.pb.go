package pb

import (
	"context"

	"google.golang.org/grpc"
)

const (
	Communicator_SendEmail_FullMethodName = "/communicator.Communicator/SendEmail"
)

type EmailType int32

const (
	EmailType_EMAIL_TYPE_UNSPECIFIED EmailType = 0
	EmailType_EMAIL_TYPE_TEXT        EmailType = 1
	EmailType_EMAIL_TYPE_HTML        EmailType = 2
)

func (x EmailType) String() string {
	switch x {
	case EmailType_EMAIL_TYPE_UNSPECIFIED:
		return "EMAIL_TYPE_UNSPECIFIED"
	case EmailType_EMAIL_TYPE_TEXT:
		return "EMAIL_TYPE_TEXT"
	case EmailType_EMAIL_TYPE_HTML:
		return "EMAIL_TYPE_HTML"
	}
	return "UNKNOWN"
}

type SendEmailRequest struct {
	To      string
	Subject string
	Body    string
	Type    EmailType
}

func (x *SendEmailRequest) GetTo() string {
	return x.To
}

func (x *SendEmailRequest) GetSubject() string {
	return x.Subject
}

func (x *SendEmailRequest) GetBody() string {
	return x.Body
}

func (x *SendEmailRequest) GetType() EmailType {
	return x.Type
}

type SendEmailResponse struct {
	Success   bool
	Message   string
	MessageId string
}

func (x *SendEmailResponse) GetSuccess() bool {
	return x.Success
}

func (x *SendEmailResponse) GetMessage() string {
	return x.Message
}

func (x *SendEmailResponse) GetMessageId() string {
	return x.MessageId
}

type CommunicatorServer interface {
	SendEmail(context.Context, *SendEmailRequest) (*SendEmailResponse, error)
}

type UnimplementedCommunicatorServer interface {
	SendEmail(context.Context, *SendEmailRequest) (*SendEmailResponse, error)
}

func RegisterCommunicatorServer(s *grpc.Server, srv CommunicatorServer) {
	s.RegisterService(&_Communicator_serviceDesc, srv)
}

var _Communicator_serviceDesc = grpc.ServiceDesc{
	ServiceName: "communicator.Communicator",
	HandlerType: (*CommunicatorServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "SendEmail",
			Handler:    _Communicator_SendEmail_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/communicator.proto",
}

func _Communicator_SendEmail_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(SendEmailRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(CommunicatorServer).SendEmail(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: Communicator_SendEmail_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(CommunicatorServer).SendEmail(ctx, req.(*SendEmailRequest))
	}
	return interceptor(ctx, in, info, handler)
}

type CommunicatorClient interface {
	SendEmail(ctx context.Context, in *SendEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error)
}

type communicatorClient struct {
	cc grpc.ClientConnInterface
}

func NewCommunicatorClient(cc grpc.ClientConnInterface) CommunicatorClient {
	return &communicatorClient{cc}
}

func (c *communicatorClient) SendEmail(ctx context.Context, in *SendEmailRequest, opts ...grpc.CallOption) (*SendEmailResponse, error) {
	out := new(SendEmailResponse)
	err := c.cc.Invoke(ctx, Communicator_SendEmail_FullMethodName, in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
