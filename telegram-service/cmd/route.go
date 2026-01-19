package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	_ "telegram-service/cmd/docs"
	"telegram-service/config"
	"telegram-service/delivery/middleware"
	routers "telegram-service/delivery/routers"
	telegrambot "telegram-service/telegram/bot"
	"telegram-service/telegram/dtos"
	"telegram-service/utils"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	httpSwagger "github.com/swaggo/http-swagger"
)

type SendMessageRequest struct {
	GroupID string `json:"groups"`
	Message string `json:"msg"`
	Phone   string `json:"phone"`
}

var taskQueue = make(chan SendMessageRequest, 100)
var accountsByPhone = make(map[string]config.TGAccountConfig)

func InitRoutes(cfg config.Config, s *Services) http.Handler {
	r := mux.NewRouter()

	// Middleware
	r.Use(middleware.LoggingMiddleware)
	r.Use(utils.AuthMiddlewareWithWhiteList(whitelist))

	// Swagger documentation
	r.PathPrefix("/swagger/").Handler(httpSwagger.Handler())

	// Public routes
	routers.SetupAuthRouter(r, s.Auth)

	// Protected routes
	routers.SetupRouter(r, s.User)
	routers.SetupRoleRouter(r, s.Role)
	routers.SetupPermissionRouter(r, s.Permission)
	routers.SetupMenuRouter(r, s.Menu)
	routers.SetupEmployeeRouter(r, s.Employee)
	routers.SetupDepartmentRouter(r, s.Department)
	r.HandleFunc("/forward-1/", func(w http.ResponseWriter, r *http.Request) {
		var req SendMessageRequest
		//	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		//		http.Error(w, "Invalid request body", http.StatusBadRequest)
		//		return
		//	}
		var userBotToUse *telegrambot.BotAccount
		var foundBotName string
		if err := r.ParseForm(); err != nil {
			log.Printf("Error parsing form data: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		req.GroupID = r.FormValue("groups")
		req.Message = r.FormValue("msg")
		req.Phone = r.FormValue("phone")

		//lookup group
		filter := dtos.TelegramGroupFilter{
			GroupName: &req.GroupID,
		}
		utils.InfoLog(req, "Request Bet Data")
		tgGroup, err := s.TgGroup.TelegramGroupServiceGetByName(&filter)
		if err != nil {
			errMsg := fmt.Sprintf("Failed to find Telegram group for ID %d in database: %v", req.GroupID, err)
			utils.ErrorLog(errMsg, fmt.Sprintf("Get Group from request not found: %s", req.Phone))
			http.Error(w, errMsg, http.StatusNotFound) // Use 404 Not Found if group is expected but not found
			return
		}
		if req.Phone != "" {
			userBotToUse = s.ActiveUserBots[req.Phone]
			if userBotToUse != nil {
				foundBotName = req.Phone
			}
		}
		if userBotToUse == nil {
			utils.ErrorLog(w, fmt.Sprintf("No active userbot found for phone number: %s", req.Phone))
			http.Error(w, fmt.Sprintf("No active userbot found for phone number: %s", req.Phone), http.StatusNotFound)
			return
		}
		sendCtx, sendCancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer sendCancel()
		err = userBotToUse.SendMessageToGroup(sendCtx, int64(tgGroup.GroupID), req.Message)
		if err != nil {
			log.Printf("ERROR sending message via bot '%s' (phone: %s) to group %d: %v", foundBotName, req.Phone, req.GroupID, err)
			http.Error(w, fmt.Sprintf("Failed to send message: %v", err), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Message sent successfully."))
		log.Printf("Message successfully sent via bot '%s' (phone: %s) to group %d.", foundBotName, req.Phone, req.GroupID)
	}).Methods("POST")

	r.HandleFunc("/forward/", func(w http.ResponseWriter, r *http.Request) {
		// Close the body to prevent resource leaks
		defer r.Body.Close()
		// Use r.FormValue, which automatically parses the form.
		req := SendMessageRequest{
			GroupID: r.FormValue("groups"),
			Message: r.FormValue("msg"),
			Phone:   r.FormValue("phone"),
		}
		// Basic validation for required fields
		if req.GroupID == "" || req.Message == "" || req.Phone == "" {
			http.Error(w, "Missing required fields (groups, msg, or phone)", http.StatusBadRequest)
			return
		}
		// Push the request onto the task queue.
		taskQueue <- req
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("Request accepted and queued for processing."))
	}).Methods("POST")
	// CORS configuration
	go WithDrawWorkerTask(s, &cfg)
	go startMessageWorker(s, &cfg)
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost", "http://54.251.193.16", "http://18.163.159.88", "*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"*"},
		AllowCredentials: true,
	})
	return corsHandler.Handler(r)
}

func StartHTTPServer(port string, handler http.Handler) error {
	return http.ListenAndServe(":"+port, handler)
}

// The worker function processes tasks from the queue.
func startMessageWorker(s *Services, cfg *config.Config) {
	for req := range taskQueue {
		// Enforce the 3-second delay between each task.
		time.Sleep(time.Duration(cfg.Telegram.Delay) * time.Second)
		// Find the group
		filter := dtos.TelegramGroupFilter{GroupName: &req.GroupID}
		tgGroup, err := s.TgGroup.TelegramGroupServiceGetByName(&filter)
		if err != nil {
			log.Printf("Worker: Failed to find Telegram group for ID %s in database: %v", req.GroupID, err)
			continue
		}

		// Find the bot
		userBotToUse := s.ActiveUserBots[req.Phone]
		if userBotToUse == nil {
			log.Printf("Worker: No active userbot found for phone number: %s", req.Phone)
			continue
		}

		// Send the message
		sendCtx, sendCancel := context.WithTimeout(context.Background(), 15*time.Second)
		err = userBotToUse.SendMessageToGroup(sendCtx, int64(tgGroup.GroupID), req.Message)
		if err != nil {
			log.Printf("Worker: ERROR sending message to group %s bot [%d]: %v", req.GroupID, req.Phone, err)
		} else {
			log.Printf("Worker: Message successfully sent to group %s.", req.GroupID)
		}
		sendCancel()
	}
}

type MainResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data Data   `json:"data"`
}
type Data struct {
	Balance      string `json:"balance"`
	FreezeAmount string `json:"freezeAmount"`
	BalanceNn    string `json:"balanceNn"`
	BalanceBacc  string `json:"balanceBacc"`
	IsDanBao     int    `json:"isDanBao"`
}

// WithDrawWorkerTask processes balance check and withdrawal tasks from the queue.
func WithDrawWorkerTask(s *Services, cfg *config.Config) {
	log.Printf("Start Processt account: %s", 111)
	apiBaseURL := cfg.Telegram.EndPoint
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	for req := range taskQueue {
		time.Sleep(time.Duration(cfg.Telegram.Delay+3) * time.Second)
		acc, ok := accountsByPhone[req.Phone]
		if !ok {
			log.Printf("Worker: Skipping task for inactive or non-existent account: %s", req.Phone)
			continue
		}

		requestURL := fmt.Sprintf("%s?tgUserId=%s", apiBaseURL, acc.Name)
		log.Printf("Checking balance for account %s (Tg User ID: %s)...", acc.PhoneNumber, acc.Name)

		resp, err := client.Get(requestURL)
		if err != nil {
			log.Printf("Error for account %s: %v", acc.PhoneNumber, err)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close() // Close the body immediately after reading

		if err != nil {
			log.Printf("Error reading body for account %s: %v", acc.PhoneNumber, err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			log.Printf("API returned non-200 status for account %s: %s", acc.PhoneNumber, resp.Status)
			continue
		}

		var balanceResp MainResponse
		if err = json.Unmarshal(body, &balanceResp); err != nil {
			log.Printf("Error unmarshaling JSON for account %s: %v", acc.PhoneNumber, err)
			continue
		}

		if balanceResp.Data.IsDanBao == 1 {
			balanceNn, err := strconv.ParseFloat(balanceResp.Data.BalanceNn, 64)
			if err != nil {
				log.Printf("Error converting BalanceNn to float for account %s: %v", acc.PhoneNumber, err)
				continue
			}
			balanceBacc, err := strconv.ParseFloat(balanceResp.Data.BalanceBacc, 64)
			if err != nil {
				log.Printf("Error converting BalanceBacc to float for account %s: %v", acc.PhoneNumber, err)
				continue
			}
			userBotToUse := s.ActiveUserBots[acc.PhoneNumber]
			if userBotToUse == nil {
				log.Printf("Worker: No active userbot found for phone number: %s", acc.PhoneNumber)
				continue
			}
			if acc.BaccGame {
				if balanceBacc < float64(cfg.Telegram.Groups[0].Min) {
					randValue := GenerateRandomValue(1000, 2500, 50)
					messageText := fmt.Sprintf("上分%d ", randValue)
					sendCtx, sendCancel := context.WithTimeout(context.Background(), 15*time.Second)
					err = userBotToUse.SendMessageToGroup(sendCtx, int64(cfg.Telegram.Groups[0].ID), messageText)
					if err != nil {
						log.Printf("Worker: ERROR sending message to group %s bot [%s]: %v", cfg.Telegram.Groups[0].ID, acc.PhoneNumber, err)
					}
					sendCancel()
				}
				if balanceBacc > float64(cfg.Telegram.Groups[0].Max) {
					randValue := GenerateRandomValue(2500, 5000, 100)
					messageText := fmt.Sprintf("下分%d ", randValue)
					sendCtx, sendCancel := context.WithTimeout(context.Background(), 15*time.Second)
					err = userBotToUse.SendMessageToGroup(sendCtx, int64(cfg.Telegram.Groups[0].ID), messageText)
					if err != nil {
						log.Printf("Worker: ERROR sending message to group %s bot [%s]: %v", cfg.Telegram.Groups[0].ID, acc.PhoneNumber, err)
					}
					sendCancel()
				}
			}
			if acc.NNGame {
				if balanceNn < float64(cfg.Telegram.Groups[0].Min) {
					randValue := GenerateRandomValue(1000, 2500, 50)
					messageText := fmt.Sprintf("牛牛上分%d ", randValue)
					sendCtx, sendCancel := context.WithTimeout(context.Background(), 15*time.Second)
					err = userBotToUse.SendMessageToGroup(sendCtx, int64(cfg.Telegram.Groups[0].ID), messageText)
					if err != nil {
						log.Printf("Worker: ERROR sending message to group %s bot [%s]: %v", cfg.Telegram.Groups[0].ID, acc.PhoneNumber, err)
					}
					sendCancel()
				}
				if balanceNn > float64(cfg.Telegram.Groups[0].Max) {
					randValue := GenerateRandomValue(2500, 5000, 100)
					messageText := fmt.Sprintf("牛牛下分%d ", randValue)
					sendCtx, sendCancel := context.WithTimeout(context.Background(), 15*time.Second)
					err = userBotToUse.SendMessageToGroup(sendCtx, int64(cfg.Telegram.Groups[0].ID), messageText)
					if err != nil {
						log.Printf("Worker: ERROR sending message to group %s bot [%s]: %v", cfg.Telegram.Groups[0].ID, acc.PhoneNumber, err)
					}
					sendCancel()
				}
			}
		}
	}
}

func GenerateRandomValue(min, max, step int) int {
	if step <= 0 {
		return min
	}

	rangeVal := (max - min) / step
	if rangeVal <= 0 {
		return min
	}

	randStep := rand.Intn(rangeVal + 1)
	return min + (randStep * step)
}
