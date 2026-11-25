package servers

import (
	"context"
	"math"
	"microservices-conversion/internal/clients"
	"microservices-conversion/internal/configs"
	"microservices-conversion/internal/loggers"
	"microservices-conversion/internal/modules"
	"microservices-conversion/internal/producers"
	"microservices-conversion/pkg/api/conversion"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func NewAppServer(appConfig *configs.AppConfig, appLogger *loggers.AppLogger, currencyClient *clients.CurrencyClient, redisClient *clients.RedisClient, kafkaProducer *producers.KafkaProducer) *AppServer {
	return &AppServer{
		appConfig:      appConfig,
		appLogger:      appLogger,
		currencyClient: currencyClient,
		redisClient:    redisClient,
		kafkaProducer:  kafkaProducer,
	}
}

/* --- --- --- */

func (server *AppServer) Convert(ctx context.Context, request *conversion.ConvertRequest) (*conversion.ConvertResponse, error) {
	if request.FromCurrency == "" || request.ToCurrency == "" {
		return nil, status.Error(codes.InvalidArgument, "FromCurrency or ToCurrency is empty")
	}

	if len(request.FromCurrency) != 3 || len(request.ToCurrency) != 3 {
		return nil, status.Error(codes.InvalidArgument, "FromCurrency or ToCurrency is not 3 chars")
	}

	for _, char := range request.FromCurrency {
		if char < 'A' || char > 'Z' {
			return nil, status.Error(codes.InvalidArgument, "FromCurrency has invalid chars")
		}
	}

	for _, char := range request.ToCurrency {
		if char < 'A' || char > 'Z' {
			return nil, status.Error(codes.InvalidArgument, "ToCurrency has invalid chars")
		}
	}

	if request.Amount <= 0 {
		return nil, status.Error(codes.InvalidArgument, "Amount must be positive")
	}

	if request.Amount > 1e12 {
		return nil, status.Error(codes.InvalidArgument, "Amount is too large")
	}

	/* --- --- --- */

	rate, err := server.rate(ctx, request.FromCurrency, request.ToCurrency)
	if err != nil {
		return nil, err
	}

	/* --- --- --- */

	server.appLogger.Info("Convert completed",
		"from_currency", request.FromCurrency,
		"to_currency", request.ToCurrency,
		"amount", request.Amount,
		"result", request.Amount*rate,
		"rate", rate,
		"request_id", modules.GetID(ctx))

	response := &conversion.ConvertResponse{
		FromCurrency: request.FromCurrency,
		ToCurrency:   request.ToCurrency,
		Amount:       request.Amount,
		Result:       request.Amount * rate,
		Rate:         rate,
	}

	/* --- --- --- */

	reqID := modules.GetID(ctx)

	go func() {
		pushCtx, cancel := context.WithTimeout(context.Background(), server.appConfig.KafkaProducer.Timeouts.PushTimeout)
		defer cancel()

		if reqID != "" {
			pushCtx = context.WithValue(pushCtx, modules.ID{}, reqID)
		}

		if err := server.kafkaProducer.Send(pushCtx, response); err != nil {
			server.appLogger.Warn("Convert failed to push event to kafka", "error", err, "request_id", reqID)
		}
	}()

	/* --- --- --- */

	return response, nil
}

/* --- --- --- */

func (server *AppServer) rate(ctx context.Context, fromCurrency string, toCurrency string) (float64, error) {
	if fromCurrency == toCurrency {
		return 1.0, nil
	}

	/* --- --- --- */

	getCtx, cancel := context.WithTimeout(ctx, server.appConfig.RedisClient.Timeouts.GetTimeout)
	defer cancel()

	if rate, ok, err := server.redisClient.Get(getCtx, fromCurrency, toCurrency); err != nil {
		server.appLogger.Warn("Convert get cache failed", "error", err, "request_id", modules.GetID(ctx))
	} else if ok {
		return rate, nil
	}

	/* --- --- --- */

	rateResponse, err := server.currencyClient.Rate(ctx, fromCurrency, toCurrency)
	if err != nil {
		server.appLogger.Error("Convert get rate failed", "error", err, "request_id", modules.GetID(ctx))
		return 0, err
	}

	if math.IsNaN(rateResponse.Rate) || math.IsInf(rateResponse.Rate, 0) || rateResponse.Rate <= 0 {
		server.appLogger.Error("Convert received invalid rate", "rate", rateResponse.Rate, "request_id", modules.GetID(ctx))
		return 0, status.Error(codes.Internal, "Convert received invalid rate")
	}

	/* --- --- --- */

	reqID := modules.GetID(ctx)

	go func() {
		setCtx, cancel := context.WithTimeout(context.Background(), server.appConfig.RedisClient.Timeouts.SetTimeout)
		defer cancel()

		if err := server.redisClient.Set(setCtx, fromCurrency, toCurrency, rateResponse.Rate); err != nil {
			server.appLogger.Warn("Convert set cache failed", "error", err, "request_id", reqID)
		}
	}()

	/* --- --- --- */

	return rateResponse.Rate, nil
}
