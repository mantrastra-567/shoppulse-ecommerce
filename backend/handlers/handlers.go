package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mantrastra-567/shoppulse-ecommerce/config"
	"github.com/mantrastra-567/shoppulse-ecommerce/middleware"
	"github.com/mantrastra-567/shoppulse-ecommerce/models"
	"github.com/mantrastra-567/shoppulse-ecommerce/services"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func RespondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func logAudit(actorEmail, actorRole, action, resource, details string) {
	if _, err := config.GetCollection("audit_logs").InsertOne(context.Background(), models.AuditLog{
		ID:         primitive.NewObjectID(),
		ActorEmail: actorEmail,
		ActorRole:  actorRole,
		Action:     action,
		Resource:   resource,
		Details:    details,
		CreatedAt:  time.Now().UTC(),
	}); err != nil {
		log.Printf("audit log insert failed: %v", err)
	}
}

func validateStrongPassword(pw string) string {
	if len(pw) < 8 {
		return "Password must be at least 8 characters long"
	}
	var up, low, num, spec bool
	for _, r := range pw {
		switch {
		case unicode.IsUpper(r):
			up = true
		case unicode.IsLower(r):
			low = true
		case unicode.IsDigit(r):
			num = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			spec = true
		}
	}
	if !up || !low || !num || !spec {
		return "Password must include uppercase, lowercase, number, and special character"
	}
	return ""
}

func Health(w http.ResponseWriter, r *http.Request) {
	dbStatus := "disconnected"
	if config.MongoDB != nil {
		if err := config.MongoDB.Client().Ping(r.Context(), nil); err == nil {
			dbStatus = "connected"
		}
	}
	redisStatus := "unavailable"
	if config.IsRedisAvailable() {
		redisStatus = "connected"
	} else if config.AppConfig.RedisDisabled {
		redisStatus = "disabled"
	}
	RespondJSON(w, 200, map[string]interface{}{
		"success":      true,
		"status":       "ok",
		"database":     dbStatus,
		"redis":        redisStatus,
		"mediaAdapter": services.NewMediaAdapter().Name(),
		"timestamp":    time.Now().UTC().Format(time.RFC3339),
	})
}

func Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string `json:"name"`
		Email     string `json:"email"`
		Password  string `json:"password"`
		AvatarURL string `json:"avatarUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Name and email are required"})
		return
	}
	if msg := validateStrongPassword(req.Password); msg != "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": msg})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	existing, err := config.GetCollection("users").CountDocuments(r.Context(), bson.M{"email": email})
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to verify email"})
		return
	}
	if existing > 0 {
		RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Email already registered"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to hash password"})
		return
	}
	var b [2]byte
	_, _ = rand.Read(b[:])
	user := models.User{
		ID:        primitive.NewObjectID(),
		UserCode:  strings.ToUpper(fmt.Sprintf("CUST%s", hex.EncodeToString(b[:]))),
		Name:      strings.TrimSpace(req.Name),
		Email:     email,
		Password:  string(hash),
		Role:      "customer",
		AvatarURL: req.AvatarURL,
		CreatedAt: time.Now().UTC(),
	}
	if _, err := config.GetCollection("users").InsertOne(r.Context(), user); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to register account"})
		return
	}
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": user})
}

func Login(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("simulate") == "outage" {
		RespondJSON(w, 503, map[string]interface{}{"success": false, "error": "Authentication service temporarily unavailable. Please retry."})
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid request body"})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	var user models.User
	err := config.GetCollection("users").FindOne(r.Context(), bson.M{"email": email}).Decode(&user)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		RespondJSON(w, 401, map[string]interface{}{"success": false, "error": "Invalid email or password"})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID.Hex(),
		"email": user.Email,
		"name":  user.Name,
		"role":  user.Role,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	})
	signed, err := token.SignedString([]byte(config.AppConfig.JWTSecret))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to issue token"})
		return
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "token": signed, "user": user})
}

func GetMe(w http.ResponseWriter, r *http.Request) {
	uidHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	uid, err := primitive.ObjectIDFromHex(uidHex)
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid user ID"})
		return
	}
	var user models.User
	if err := config.GetCollection("users").FindOne(r.Context(), bson.M{"_id": uid}).Decode(&user); err != nil {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "User not found"})
		return
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": user})
}

func ListItems(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	category := q.Get("category")
	search := strings.TrimSpace(q.Get("search"))
	sortBy := q.Get("sort")
	includeExpired := q.Get("includeExpired") == "true"
	minGuests, _ := strconv.Atoi(q.Get("minGuests"))
	experience := strings.TrimSpace(q.Get("experience"))
	locFilter := strings.TrimSpace(q.Get("location"))
	availCheckIn := strings.TrimSpace(q.Get("checkIn"))
	availCheckOut := strings.TrimSpace(q.Get("checkOut"))

	if dStr := q.Get("delayMs"); dStr != "" {
		if ms, err := strconv.Atoi(dStr); err == nil && ms > 0 && ms <= 5000 {
			time.Sleep(time.Duration(ms) * time.Millisecond)
		}
	}

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 9
	}

	if cached, ok := services.GetCachedCatalog(r.Context(), category, search, sortBy, page, limit, includeExpired); ok {
		RespondJSON(w, 200, map[string]interface{}{"success": true, "data": cached})
		return
	}

	filter := bson.M{"isDeleted": bson.M{"$ne": true}}
	if search != "" {
		filter["$or"] = []bson.M{
			{"title": bson.M{"$regex": search, "$options": "i"}},
			{"description": bson.M{"$regex": search, "$options": "i"}},
		}
	}

	sortDoc := bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: 1}}
	switch sortBy {
	case "price_asc":
		sortDoc = bson.D{{Key: "price", Value: 1}, {Key: "createdAt", Value: -1}}
	case "price_desc":
		sortDoc = bson.D{{Key: "price", Value: -1}, {Key: "createdAt", Value: -1}}
	case "rating":
		sortDoc = bson.D{{Key: "rating", Value: -1}, {Key: "createdAt", Value: 1}}
	}

	coll := config.GetCollection("items")
	cur, err := coll.Find(r.Context(), filter, options.Find().SetSort(sortDoc))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch items"})
		return
	}
	defer cur.Close(r.Context())

	var allItems []models.PrimaryItem
	if err := cur.All(r.Context(), &allItems); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to decode items"})
		return
	}

	filtered := make([]models.PrimaryItem, 0)
	for _, it := range allItems {
		if category != "" && category != "All" && it.Category != category {
			continue
		}
		if !includeExpired && it.Status == "expired" {
			continue
		}
		if minGuests > 0 && it.Capacity < minGuests {
			continue
		}
		if experience != "" && experience != "All" && !strings.EqualFold(it.ExperienceLevel, experience) {
			continue
		}
		if locFilter != "" && !strings.Contains(strings.ToLower(it.Location), strings.ToLower(locFilter)) {
			continue
		}
		if availCheckIn != "" && availCheckOut != "" {
			if ci, err1 := time.Parse("2006-01-02", availCheckIn); err1 == nil {
				if co, err2 := time.Parse("2006-01-02", availCheckOut); err2 == nil && co.After(ci) {
					overlapCount, _ := config.GetCollection("records").CountDocuments(r.Context(), bson.M{
						"targetId": it.ID,
						"status":   bson.M{"$ne": "cancelled"},
						"checkIn":  bson.M{"$lt": co},
						"checkOut": bson.M{"$gt": ci},
					})
					if overlapCount > 0 {
						continue
					}
				}
			}
		}
		filtered = append(filtered, it)
	}

	total := int64(len(filtered))
	start := (page - 1) * limit
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	items := filtered[start:end]
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	pageRes := &services.CatalogPage{
		Items:      items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}
	services.SetCachedCatalog(r.Context(), category, search, sortBy, page, limit, includeExpired, pageRes)
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": pageRes})
}

func GetItem(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid item ID"})
		return
	}
	var item models.PrimaryItem
	err = config.GetCollection("items").FindOne(r.Context(), bson.M{"_id": id, "isDeleted": bson.M{"$ne": true}}).Decode(&item)
	if err != nil {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Item not found"})
		return
	}
	services.RecordTrending(r.Context(), item.ID.Hex(), 1)
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": item})
}

func GetTrending(w http.ResponseWriter, r *http.Request) {
	ids := services.GetTrendingIDs(r.Context(), 6)
	var objIDs []primitive.ObjectID
	for _, s := range ids {
		if oid, err := primitive.ObjectIDFromHex(s); err == nil {
			objIDs = append(objIDs, oid)
		}
	}
	filter := bson.M{"isDeleted": bson.M{"$ne": true}, "status": "active"}
	if len(objIDs) > 0 {
		filter["_id"] = bson.M{"$in": objIDs}
	}
	cur, _ := config.GetCollection("items").Find(r.Context(), filter, options.Find().SetSort(bson.D{{Key: "rating", Value: -1}}).SetLimit(6))
	var items []models.PrimaryItem
	if cur != nil {
		_ = cur.All(r.Context(), &items)
		cur.Close(r.Context())
	}
	if items == nil {
		items = []models.PrimaryItem{}
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": items})
}

func CreateItem(w http.ResponseWriter, r *http.Request) {
	var item models.PrimaryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil || strings.TrimSpace(item.Title) == "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Title and valid payload are required"})
		return
	}
	if item.Price < 0 || item.Capacity < 0 {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Price and capacity must be non-negative"})
		return
	}
	item.ID = primitive.NewObjectID()
	if item.Slug == "" {
		slugBase := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(item.Title), " ", "-"))
		item.Slug = slugBase + "-" + item.ID.Hex()[18:]
	}
	if item.Status == "" {
		item.Status = "active"
	}
	item.CreatedAt = time.Now().UTC()
	item.UpdatedAt = time.Now().UTC()
	if _, err := config.GetCollection("items").InsertOne(r.Context(), item); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to create item"})
		return
	}
	services.InvalidateCatalogCache(r.Context())
	actor, _ := r.Context().Value(middleware.UserEmailKey).(string)
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	logAudit(actor, role, "create", "product", item.Title)
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": item})
}

func UpdateItem(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	var update map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid body"})
		return
	}
	delete(update, "_id")
	delete(update, "isDeleted")
	update["updatedAt"] = time.Now().UTC()
	res, err := config.GetCollection("items").UpdateOne(
		r.Context(),
		bson.M{"_id": id, "isDeleted": bson.M{"$ne": true}},
		bson.M{"$set": update},
	)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to update item"})
		return
	}
	if res.MatchedCount == 0 {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Item not found"})
		return
	}
	services.InvalidateCatalogCache(r.Context())
	actor, _ := r.Context().Value(middleware.UserEmailKey).(string)
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	logAudit(actor, role, "update", "product", id.Hex())
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

func DeleteItem(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	res, err := config.GetCollection("items").UpdateOne(
		r.Context(),
		bson.M{"_id": id, "isDeleted": bson.M{"$ne": true}},
		bson.M{"$set": bson.M{"isDeleted": true, "updatedAt": time.Now().UTC()}},
	)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to delete item"})
		return
	}
	if res.MatchedCount == 0 {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Item not found"})
		return
	}
	services.InvalidateCatalogCache(r.Context())
	actor, _ := r.Context().Value(middleware.UserEmailKey).(string)
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	logAudit(actor, role, "delete", "product", id.Hex())
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

func CreateRecord(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TargetID        string   `json:"targetId"`
		VariantLabel    string   `json:"variantLabel"`
		Quantity        int      `json:"quantity"`
		Guests          int      `json:"guests"`
		TotalPrice      *float64 `json:"totalPrice"`
		CheckIn         string   `json:"checkIn"`
		CheckOut        string   `json:"checkOut"`
		SlotTime        string   `json:"slotTime"`
		AppointmentDate string   `json:"appointmentDate"`
		ShippingAddress string   `json:"shippingAddress"`
		ResumeURL       string   `json:"resumeUrl"`
		Notes           string   `json:"notes"`
		AttachmentURL   string   `json:"attachmentUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid payload"})
		return
	}
	if req.Quantity <= 0 {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Quantity must be greater than 0"})
		return
	}
	targetID, err := primitive.ObjectIDFromHex(req.TargetID)
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid target ID"})
		return
	}
	var item models.PrimaryItem
	if err := config.GetCollection("items").FindOne(r.Context(), bson.M{"_id": targetID, "isDeleted": bson.M{"$ne": true}}).Decode(&item); err != nil {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Target item not found"})
		return
	}
	if item.Capacity < req.Quantity {
		RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Insufficient stock or capacity available"})
		return
	}

	unitPrice := item.Price
	for _, v := range item.Variants {
		if v.Label == req.VariantLabel || v.ID == req.VariantLabel {
			unitPrice = v.Price
			break
		}
	}

	var ciPtr, coPtr *time.Time
	multiplier := req.Quantity
	if req.CheckIn != "" && req.CheckOut != "" {
		ci, err1 := time.Parse("2006-01-02", req.CheckIn)
		co, err2 := time.Parse("2006-01-02", req.CheckOut)
		if err1 != nil || err2 != nil || !co.After(ci) {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Check-out date must be after check-in date"})
			return
		}
		overlapCount, _ := config.GetCollection("records").CountDocuments(r.Context(), bson.M{
			"targetId": targetID,
			"status":   bson.M{"$ne": "cancelled"},
			"checkIn":  bson.M{"$lt": co},
			"checkOut": bson.M{"$gt": ci},
		})
		if overlapCount > 0 {
			RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Selected dates overlap an existing reservation"})
			return
		}
		ciPtr, coPtr = &ci, &co
		nights := int(co.Sub(ci).Hours() / 24)
		if nights > 0 {
			multiplier = nights * req.Quantity
		}
	}

	userIDHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	userEmail, _ := r.Context().Value(middleware.UserEmailKey).(string)
	userName, _ := r.Context().Value(middleware.UserNameKey).(string)
	uid, _ := primitive.ObjectIDFromHex(userIDHex)

	var rb [2]byte
	_, _ = rand.Read(rb[:])
	rec := models.SecondaryRecord{
		ID:              primitive.NewObjectID(),
		ReferenceCode:   strings.ToUpper(fmt.Sprintf("ORD-%s", hex.EncodeToString(rb[:]))),
		UserID:          uid,
		UserEmail:       userEmail,
		UserName:        userName,
		TargetID:        item.ID,
		TargetTitle:     item.Title,
		VariantLabel:    req.VariantLabel,
		Quantity:        req.Quantity,
		UnitPrice:       unitPrice,
		TotalPrice:      unitPrice*float64(multiplier) + item.CleaningFee,
		Guests:          req.Guests,
		CheckIn:         ciPtr,
		CheckOut:        coPtr,
		SlotTime:        req.SlotTime,
		AppointmentDate: req.AppointmentDate,
		ShippingAddress: req.ShippingAddress,
		ResumeURL:       req.ResumeURL,
		Notes:           req.Notes,
		AttachmentURL:   req.AttachmentURL,
		Status:          "confirmed",
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
	if _, err := config.GetCollection("records").InsertOne(r.Context(), rec); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to save record"})
		return
	}
	_, _ = config.GetCollection("items").UpdateOne(r.Context(), bson.M{"_id": item.ID}, bson.M{"$inc": bson.M{"capacity": -req.Quantity}})
	services.InvalidateCatalogCache(r.Context())
	services.RecordTrending(r.Context(), item.ID.Hex(), float64(req.Quantity))
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": rec})
}

func ListMyRecords(w http.ResponseWriter, r *http.Request) {
	userIDHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	uid, _ := primitive.ObjectIDFromHex(userIDHex)
	cur, err := config.GetCollection("records").Find(r.Context(), bson.M{"userId": uid}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch records"})
		return
	}
	defer cur.Close(r.Context())
	var rows []models.SecondaryRecord
	_ = cur.All(r.Context(), &rows)
	if rows == nil {
		rows = []models.SecondaryRecord{}
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": rows})
}

func GetRecordByID(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid record ID"})
		return
	}
	var rec models.SecondaryRecord
	if err := config.GetCollection("records").FindOne(r.Context(), bson.M{"_id": id}).Decode(&rec); err != nil {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Record not found"})
		return
	}
	userIDHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	if rec.UserID.Hex() != userIDHex && role != "admin" && role != "super_admin" {
		RespondJSON(w, 403, map[string]interface{}{"success": false, "error": "Access denied"})
		return
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": rec})
}

func CancelRecord(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	var rec models.SecondaryRecord
	if err := config.GetCollection("records").FindOne(r.Context(), bson.M{"_id": id}).Decode(&rec); err != nil {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Record not found"})
		return
	}
	userIDHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	if rec.UserID.Hex() != userIDHex {
		RespondJSON(w, 403, map[string]interface{}{"success": false, "error": "Not your record"})
		return
	}
	if rec.Status == "completed" || rec.Status == "cancelled" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Cannot cancel a " + rec.Status + " record"})
		return
	}
	if _, err := config.GetCollection("records").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": bson.M{"status": "cancelled", "updatedAt": time.Now().UTC()}}); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to cancel record"})
		return
	}
	_, _ = config.GetCollection("items").UpdateOne(r.Context(), bson.M{"_id": rec.TargetID}, bson.M{"$inc": bson.M{"capacity": rec.Quantity}})
	services.InvalidateCatalogCache(r.Context())
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

func AdminStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	itemsCount, _ := config.GetCollection("items").CountDocuments(ctx, bson.M{"isDeleted": bson.M{"$ne": true}})
	recordsCount, _ := config.GetCollection("records").CountDocuments(ctx, bson.M{})
	usersCount, _ := config.GetCollection("users").CountDocuments(ctx, bson.M{})
	RespondJSON(w, 200, map[string]interface{}{
		"success": true,
		"data":    map[string]int64{"items": itemsCount, "records": recordsCount, "users": usersCount},
	})
}

func AdminListRecords(w http.ResponseWriter, r *http.Request) {
	cur, err := config.GetCollection("records").Find(r.Context(), bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch records"})
		return
	}
	defer cur.Close(r.Context())
	var rows []models.SecondaryRecord
	_ = cur.All(r.Context(), &rows)
	if rows == nil {
		rows = []models.SecondaryRecord{}
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": rows})
}

func UpdateRecordStatus(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Status) == "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Valid status is required"})
		return
	}
	var rec models.SecondaryRecord
	if err := config.GetCollection("records").FindOne(r.Context(), bson.M{"_id": id}).Decode(&rec); err != nil {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Record not found"})
		return
	}
	if rec.Status == "cancelled" || rec.Status == "completed" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Cannot update a " + rec.Status + " record"})
		return
	}
	if _, err := config.GetCollection("records").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": bson.M{"status": body.Status, "updatedAt": time.Now().UTC()}}); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to update record status"})
		return
	}
	actor, _ := r.Context().Value(middleware.UserEmailKey).(string)
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	logAudit(actor, role, "status_"+body.Status, "order", rec.ReferenceCode)
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

func ListAdminUsers(w http.ResponseWriter, r *http.Request) {
	cur, err := config.GetCollection("users").Find(r.Context(), bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to load users"})
		return
	}
	defer cur.Close(r.Context())
	var users []models.User
	_ = cur.All(r.Context(), &users)
	if users == nil {
		users = []models.User{}
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": users})
}

func ResetUserPassword(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid user ID"})
		return
	}
	var b [4]byte
	_, _ = rand.Read(b[:])
	rawPw := "Temp@" + hex.EncodeToString(b[:])
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPw), 10)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to generate password"})
		return
	}
	if _, err := config.GetCollection("users").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": bson.M{"password": string(hash)}}); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to reset password"})
		return
	}
	actor, _ := r.Context().Value(middleware.UserEmailKey).(string)
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	logAudit(actor, role, "reset_password", "user", id.Hex())
	RespondJSON(w, 200, map[string]interface{}{"success": true, "newPassword": rawPw})
}

func CreateAdminUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Name and email are required"})
		return
	}
	if msg := validateStrongPassword(req.Password); msg != "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": msg})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	existing, _ := config.GetCollection("users").CountDocuments(r.Context(), bson.M{"email": email})
	if existing > 0 {
		RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Email already registered"})
		return
	}
	if req.Role != "admin" && req.Role != "super_admin" {
		req.Role = "admin"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to hash password"})
		return
	}
	var b [2]byte
	_, _ = rand.Read(b[:])
	user := models.User{
		ID:        primitive.NewObjectID(),
		UserCode:  strings.ToUpper("ADM" + hex.EncodeToString(b[:])),
		Name:      strings.TrimSpace(req.Name),
		Email:     email,
		Password:  string(hash),
		Role:      req.Role,
		CreatedAt: time.Now().UTC(),
	}
	if _, err := config.GetCollection("users").InsertOne(r.Context(), user); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to create admin"})
		return
	}
	actor, _ := r.Context().Value(middleware.UserEmailKey).(string)
	logAudit(actor, "super_admin", "create_admin", "user", user.Email)
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": user})
}

func DeleteAdminUser(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	if _, err := config.GetCollection("users").DeleteOne(r.Context(), bson.M{"_id": id}); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to delete user"})
		return
	}
	actor, _ := r.Context().Value(middleware.UserEmailKey).(string)
	logAudit(actor, "super_admin", "delete_user", "user", id.Hex())
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

func GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 10
	}
	coll := config.GetCollection("audit_logs")
	total, _ := coll.CountDocuments(r.Context(), bson.M{})
	skip := int64((page - 1) * limit)
	cur, err := coll.Find(r.Context(), bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: 1}}).SetSkip(skip).SetLimit(int64(limit)))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch audit logs"})
		return
	}
	defer cur.Close(r.Context())
	var logs []models.AuditLog
	_ = cur.All(r.Context(), &logs)
	if logs == nil {
		logs = []models.AuditLog{}
	}
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	RespondJSON(w, 200, map[string]interface{}{
		"success":    true,
		"data":       logs,
		"total":      total,
		"page":       page,
		"limit":      limit,
		"totalPages": totalPages,
	})
}

func UploadImage(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(12 << 20)
	file, header, err := r.FormFile("image")
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "No image file uploaded (expected field 'image')"})
		return
	}
	defer file.Close()

	adapter := services.NewMediaAdapter()
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	res, err := adapter.Upload(ctx, file, header, services.UploadOptions{
		Folder: "shoppulse-ecommerce",
		Width:  800,
		Height: 450,
	})
	if err != nil {
		switch err.(type) {
		case *services.ValidationError:
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": err.Error()})
		case *services.ConfigError:
			RespondJSON(w, 503, map[string]interface{}{"success": false, "error": err.Error()})
		default:
			RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Media upload failed"})
		}
		return
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "url": res.URL, "provider": res.Provider})
}