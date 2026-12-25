package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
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
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

var allowedItemStatuses = map[string]bool{
	"active":   true,
	"draft":    true,
	"inactive": true,
	"expired":  true,
	"archived": true,
}

var allowedOrderTransitions = map[string]map[string]bool{
	"pending": {
		"confirmed": true,
		"shipped":   true,
		"cancelled": true,
	},
	"confirmed": {
		"shipped":   true,
		"cancelled": true,
	},
	"shipped": {
		"delivered": true,
		"completed": true,
	},
	"delivered": {
		"completed": true,
	},
}

func RespondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func logAudit(actorEmail, actorRole, action, resource, details string) {
	_, _ = config.GetCollection("audit_logs").InsertOne(context.Background(), models.AuditLog{
		ID:         primitive.NewObjectID(),
		ActorEmail: actorEmail,
		ActorRole:  actorRole,
		Action:     action,
		Resource:   resource,
		Details:    details,
		CreatedAt:  time.Now().UTC(),
	})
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

func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	parts := strings.Split(email, "@")
	return len(parts) == 2 && parts[0] != "" && strings.Contains(parts[1], ".")
}

func isSafeURL(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return true
	}
	if strings.HasPrefix(trimmed, "/") && !strings.HasPrefix(trimmed, "//") {
		return true
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return (scheme == "http" || scheme == "https") && u.Host != ""
}

func parseDateValue(v interface{}) (*time.Time, bool) {
	if v == nil {
		return nil, true
	}
	s, ok := v.(string)
	if !ok {
		return nil, false
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, true
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			if layout == "2006-01-02" {
				t = time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.UTC)
			} else {
				t = t.UTC()
			}
			return &t, true
		}
	}
	return nil, false
}

func toFloat64(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, false
		}
		return n, true
	case json.Number:
		f, err := n.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

func toInt(v interface{}) (int, bool) {
	f, ok := toFloat64(v)
	if !ok || math.Trunc(f) != f {
		return 0, false
	}
	return int(f), true
}

func restoreInventory(ctx context.Context, targetID primitive.ObjectID, variantLabel string, quantity int) {
	if quantity <= 0 {
		return
	}
	coll := config.GetCollection("items")
	if variantLabel != "" {
		res, err := coll.UpdateOne(ctx, bson.M{
			"_id": targetID,
			"variants": bson.M{
				"$elemMatch": bson.M{
					"$or": []bson.M{
						{"label": variantLabel},
						{"id": variantLabel},
					},
				},
			},
		}, bson.M{
			"$inc": bson.M{
				"capacity":         quantity,
				"variants.$.stock": quantity,
			},
			"$set": bson.M{"updatedAt": time.Now().UTC()},
		})
		if err == nil && res.MatchedCount > 0 {
			return
		}
	}
	_, _ = coll.UpdateOne(ctx, bson.M{"_id": targetID}, bson.M{
		"$inc": bson.M{"capacity": quantity},
		"$set": bson.M{"updatedAt": time.Now().UTC()},
	})
}

func emailLookupFilter(email string) bson.M {
	return bson.M{
		"email": primitive.Regex{
			Pattern: "^" + regexp.QuoteMeta(email) + "$",
			Options: "i",
		},
	}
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
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid request body"})
		return
	}
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if name == "" || email == "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Name and email are required"})
		return
	}
	if !isValidEmail(email) {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Please provide a valid email address"})
		return
	}
	if !isSafeURL(req.AvatarURL) {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid avatar URL"})
		return
	}
	if msg := validateStrongPassword(req.Password); msg != "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": msg})
		return
	}
	existing, err := config.GetCollection("users").CountDocuments(r.Context(), emailLookupFilter(email))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to verify email availability"})
		return
	}
	if existing > 0 {
		RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Email already registered"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to secure password"})
		return
	}
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to generate account code"})
		return
	}
	user := models.User{
		ID:        primitive.NewObjectID(),
		UserCode:  strings.ToUpper(fmt.Sprintf("CUST%s", hex.EncodeToString(b[:]))),
		Name:      name,
		Email:     email,
		Password:  string(hash),
		Role:      "customer",
		AvatarURL: strings.TrimSpace(req.AvatarURL),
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
	if email == "" || req.Password == "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Email and password are required"})
		return
	}
	var user models.User
	err := config.GetCollection("users").FindOne(r.Context(), emailLookupFilter(email)).Decode(&user)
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
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to create session token"})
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
	category := strings.TrimSpace(q.Get("category"))
	search := strings.TrimSpace(q.Get("search"))
	sortBy := strings.TrimSpace(q.Get("sort"))
	includeExpired := q.Get("includeExpired") == "true"
	minGuests, _ := strconv.Atoi(q.Get("minGuests"))
	experience := strings.TrimSpace(q.Get("experience"))
	locFilter := strings.TrimSpace(q.Get("location"))
	availCheckIn := strings.TrimSpace(q.Get("checkIn"))
	availCheckOut := strings.TrimSpace(q.Get("checkOut"))

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 9
	}

	cacheQuery := services.CatalogCacheQuery{
		Category:       category,
		Search:         search,
		Sort:           sortBy,
		Page:           page,
		Limit:          limit,
		IncludeExpired: includeExpired,
		MinGuests:      minGuests,
		Experience:     experience,
		Location:       locFilter,
		CheckIn:        availCheckIn,
		CheckOut:       availCheckOut,
	}

	if cached, ok := services.GetCachedCatalog(r.Context(), cacheQuery); ok {
		RespondJSON(w, 200, map[string]interface{}{"success": true, "data": cached})
		return
	}

	now := time.Now().UTC()
	andClauses := []bson.M{
		{"isDeleted": bson.M{"$ne": true}},
	}
	if category != "" && category != "All" {
		andClauses = append(andClauses, bson.M{"category": category})
	}
	if !includeExpired {
		andClauses = append(andClauses, bson.M{"status": bson.M{"$ne": "expired"}})
		andClauses = append(andClauses, bson.M{
			"$or": []bson.M{
				{"expiresAt": bson.M{"$exists": false}},
				{"expiresAt": nil},
				{"expiresAt": bson.M{"$gt": now}},
			},
		})
	}
	if search != "" {
		escaped := regexp.QuoteMeta(search)
		andClauses = append(andClauses, bson.M{
			"$or": []bson.M{
				{"title": bson.M{"$regex": escaped, "$options": "i"}},
				{"description": bson.M{"$regex": escaped, "$options": "i"}},
			},
		})
	}
	if minGuests > 0 {
		andClauses = append(andClauses, bson.M{"capacity": bson.M{"$gte": minGuests}})
	}
	if experience != "" && experience != "All" {
		andClauses = append(andClauses, bson.M{
			"experienceLevel": primitive.Regex{
				Pattern: "^" + regexp.QuoteMeta(experience) + "$",
				Options: "i",
			},
		})
	}
	if locFilter != "" {
		andClauses = append(andClauses, bson.M{
			"location": bson.M{"$regex": regexp.QuoteMeta(locFilter), "$options": "i"},
		})
	}

	filter := bson.M{"$and": andClauses}

	sortDoc := bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: 1}}
	switch sortBy {
	case "price_asc":
		sortDoc = bson.D{{Key: "price", Value: 1}, {Key: "createdAt", Value: -1}, {Key: "_id", Value: 1}}
	case "price_desc":
		sortDoc = bson.D{{Key: "price", Value: -1}, {Key: "createdAt", Value: -1}, {Key: "_id", Value: 1}}
	case "rating":
		sortDoc = bson.D{{Key: "rating", Value: -1}, {Key: "createdAt", Value: 1}, {Key: "_id", Value: 1}}
	}

	coll := config.GetCollection("items")

	var (
		items []models.PrimaryItem
		total int64
	)

	hasDateFilter := false
	var ci, co time.Time
	if availCheckIn != "" && availCheckOut != "" {
		ciParsed, err1 := time.Parse("2006-01-02", availCheckIn)
		coParsed, err2 := time.Parse("2006-01-02", availCheckOut)
		if err1 == nil && err2 == nil && coParsed.After(ciParsed) {
			hasDateFilter = true
			ci, co = ciParsed, coParsed
		}
	}

	if !hasDateFilter {
		var err error
		total, err = coll.CountDocuments(r.Context(), filter)
		if err != nil {
			RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to count items"})
			return
		}
		skip := int64((page - 1) * limit)
		opts := options.Find().SetSort(sortDoc).SetSkip(skip).SetLimit(int64(limit))
		cur, err := coll.Find(r.Context(), filter, opts)
		if err != nil {
			RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch items"})
			return
		}
		defer cur.Close(r.Context())
		if err := cur.All(r.Context(), &items); err != nil {
			RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to decode items"})
			return
		}
		if items == nil {
			items = []models.PrimaryItem{}
		}
	} else {
		cur, err := coll.Find(r.Context(), filter, options.Find().SetSort(sortDoc))
		if err != nil {
			RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch items"})
			return
		}
		defer cur.Close(r.Context())
		var candidates []models.PrimaryItem
		if err := cur.All(r.Context(), &candidates); err != nil {
			RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to decode items"})
			return
		}
		filtered := make([]models.PrimaryItem, 0, len(candidates))
		for _, it := range candidates {
			overlapCount, _ := config.GetCollection("records").CountDocuments(r.Context(), bson.M{
				"targetId": it.ID,
				"status":   bson.M{"$ne": "cancelled"},
				"checkIn":  bson.M{"$lt": co},
				"checkOut": bson.M{"$gt": ci},
			})
			if overlapCount > 0 {
				continue
			}
			filtered = append(filtered, it)
		}
		total = int64(len(filtered))
		start := (page - 1) * limit
		if start > len(filtered) {
			start = len(filtered)
		}
		end := start + limit
		if end > len(filtered) {
			end = len(filtered)
		}
		items = filtered[start:end]
	}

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
	services.SetCachedCatalog(r.Context(), cacheQuery, pageRes)
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": pageRes})
}

func GetItem(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid product ID"})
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
	now := time.Now().UTC()
	ids := services.GetTrendingIDs(r.Context(), 6)
	var objIDs []primitive.ObjectID
	for _, s := range ids {
		if oid, err := primitive.ObjectIDFromHex(s); err == nil {
			objIDs = append(objIDs, oid)
		}
	}
	filter := bson.M{
		"isDeleted": bson.M{"$ne": true},
		"status":    "active",
		"$or": []bson.M{
			{"expiresAt": bson.M{"$exists": false}},
			{"expiresAt": nil},
			{"expiresAt": bson.M{"$gt": now}},
		},
	}
	if len(objIDs) > 0 {
		filter["_id"] = bson.M{"$in": objIDs}
	}
	cur, err := config.GetCollection("items").Find(r.Context(), filter, options.Find().SetSort(bson.D{{Key: "rating", Value: -1}}).SetLimit(6))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch trending products"})
		return
	}
	defer cur.Close(r.Context())
	var items []models.PrimaryItem
	if err := cur.All(r.Context(), &items); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to decode trending products"})
		return
	}
	if len(objIDs) > 0 && len(items) > 1 {
		byID := make(map[string]models.PrimaryItem, len(items))
		for _, it := range items {
			byID[it.ID.Hex()] = it
		}
		ordered := make([]models.PrimaryItem, 0, len(items))
		for _, oid := range objIDs {
			if it, ok := byID[oid.Hex()]; ok {
				ordered = append(ordered, it)
			}
		}
		items = ordered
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
	if item.Price < 0 || item.Capacity < 0 || item.CleaningFee < 0 {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Price, capacity, and fees must be non-negative"})
		return
	}
	if !isSafeURL(item.ImageURL) {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid image URL"})
		return
	}
	for _, g := range item.Gallery {
		if !isSafeURL(g) {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid gallery image URL"})
			return
		}
	}
	seenVariantIDs := make(map[string]bool, len(item.Variants))
	seenVariantLabels := make(map[string]bool, len(item.Variants))
	for i := range item.Variants {
		item.Variants[i].ID = strings.TrimSpace(item.Variants[i].ID)
		item.Variants[i].Label = strings.TrimSpace(item.Variants[i].Label)
		if item.Variants[i].Label == "" {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Variant label cannot be empty"})
			return
		}
		if item.Variants[i].ID == "" {
			item.Variants[i].ID = fmt.Sprintf("v%d", i+1)
		}
		if item.Variants[i].Price < 0 || item.Variants[i].Stock < 0 {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Variant price and stock must be non-negative"})
			return
		}
		if seenVariantIDs[item.Variants[i].ID] || seenVariantLabels[strings.ToLower(item.Variants[i].Label)] {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Duplicate variant ID or label"})
			return
		}
		seenVariantIDs[item.Variants[i].ID] = true
		seenVariantLabels[strings.ToLower(item.Variants[i].Label)] = true
	}
	item.ID = primitive.NewObjectID()
	item.Title = strings.TrimSpace(item.Title)
	item.Category = strings.TrimSpace(item.Category)
	if item.Slug == "" {
		item.Slug = strings.ToLower(strings.ReplaceAll(item.Title, " ", "-")) + "-" + item.ID.Hex()[18:]
	}
	if item.Status == "" {
		item.Status = "active"
	} else if !allowedItemStatuses[item.Status] {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid product status"})
		return
	}
	item.IsDeleted = false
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
	var raw map[string]interface{}
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	if err := dec.Decode(&raw); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid body"})
		return
	}

	update := bson.M{}
	if v, ok := raw["title"]; ok {
		s, ok := v.(string)
		if !ok || strings.TrimSpace(s) == "" {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Title must be a non-empty string"})
			return
		}
		update["title"] = strings.TrimSpace(s)
	}
	for _, field := range []string{"subtitle", "description", "category", "location", "doctorName", "scheduleDate", "experienceLevel", "salaryRange", "instructorName"} {
		if v, ok := raw[field]; ok {
			if s, ok := v.(string); ok {
				update[field] = strings.TrimSpace(s)
			}
		}
	}
	if v, ok := raw["imageUrl"]; ok {
		s, ok := v.(string)
		if !ok || !isSafeURL(s) {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid image URL"})
			return
		}
		update["imageUrl"] = strings.TrimSpace(s)
	}
	if v, ok := raw["status"]; ok {
		s, ok := v.(string)
		if !ok || !allowedItemStatuses[s] {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid product status"})
			return
		}
		update["status"] = s
	}
	if v, ok := raw["price"]; ok {
		f, ok := toFloat64(v)
		if !ok || f < 0 {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Price must be a non-negative number"})
			return
		}
		update["price"] = f
	}
	if v, ok := raw["cleaningFee"]; ok {
		f, ok := toFloat64(v)
		if !ok || f < 0 {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Cleaning fee must be a non-negative number"})
			return
		}
		update["cleaningFee"] = f
	}
	if v, ok := raw["capacity"]; ok {
		n, ok := toInt(v)
		if !ok || n < 0 {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Capacity must be a non-negative integer"})
			return
		}
		update["capacity"] = n
	}
	if v, ok := raw["expiresAt"]; ok {
		parsed, ok := parseDateValue(v)
		if !ok {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid expiresAt date format"})
			return
		}
		update["expiresAt"] = parsed
	}
	if v, ok := raw["variants"]; ok {
		b, err := json.Marshal(v)
		if err != nil {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid variants payload"})
			return
		}
		var variants []models.Variant
		if err := json.Unmarshal(b, &variants); err != nil {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid variants payload"})
			return
		}
		seenIDs := make(map[string]bool, len(variants))
		seenLabels := make(map[string]bool, len(variants))
		for i := range variants {
			variants[i].ID = strings.TrimSpace(variants[i].ID)
			variants[i].Label = strings.TrimSpace(variants[i].Label)
			if variants[i].Label == "" {
				RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Variant label cannot be empty"})
				return
			}
			if variants[i].ID == "" {
				variants[i].ID = fmt.Sprintf("v%d", i+1)
			}
			if variants[i].Price < 0 || variants[i].Stock < 0 {
				RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Variant price and stock must be non-negative"})
				return
			}
			if seenIDs[variants[i].ID] || seenLabels[strings.ToLower(variants[i].Label)] {
				RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Duplicate variant ID or label"})
				return
			}
			seenIDs[variants[i].ID] = true
			seenLabels[strings.ToLower(variants[i].Label)] = true
		}
		update["variants"] = variants
	}

	// Sync variant stock when admin restocks/adjusts top-level capacity without sending explicit variants.
	if newCapRaw, hasCap := update["capacity"]; hasCap {
		if _, hasVariants := update["variants"]; !hasVariants {
			var existingItem models.PrimaryItem
			if err := config.GetCollection("items").FindOne(r.Context(), bson.M{"_id": id, "isDeleted": bson.M{"$ne": true}}).Decode(&existingItem); err == nil && len(existingItem.Variants) > 0 {
				newCap := newCapRaw.(int)
				delta := newCap - existingItem.Capacity
				if delta != 0 {
					synced := make([]models.Variant, len(existingItem.Variants))
					for i, vr := range existingItem.Variants {
						nextStock := vr.Stock + delta
						if nextStock < 0 {
							nextStock = 0
						}
						if nextStock > newCap {
							nextStock = newCap
						}
						vr.Stock = nextStock
						synced[i] = vr
					}
					update["variants"] = synced
				}
			}
		}
	}
	if v, ok := raw["gallery"]; ok {
		b, err := json.Marshal(v)
		if err != nil {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid gallery payload"})
			return
		}
		var gallery []string
		if err := json.Unmarshal(b, &gallery); err != nil {
			RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid gallery payload"})
			return
		}
		for _, g := range gallery {
			if !isSafeURL(g) {
				RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid gallery image URL"})
				return
			}
		}
		update["gallery"] = gallery
	}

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
		TargetID        string `json:"targetId"`
		VariantLabel    string `json:"variantLabel"`
		Quantity        int    `json:"quantity"`
		Guests          int    `json:"guests"`
		CheckIn         string `json:"checkIn"`
		CheckOut        string `json:"checkOut"`
		SlotTime        string `json:"slotTime"`
		AppointmentDate string `json:"appointmentDate"`
		ShippingAddress string `json:"shippingAddress"`
		ResumeURL       string `json:"resumeUrl"`
		Notes           string `json:"notes"`
		AttachmentURL   string `json:"attachmentUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid payload"})
		return
	}
	if req.Quantity <= 0 {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Quantity must be at least 1"})
		return
	}
	if req.Guests < 0 {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Guests must be non-negative"})
		return
	}
	if !isSafeURL(req.ResumeURL) || !isSafeURL(req.AttachmentURL) {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid URL provided"})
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
	if item.Status == "expired" || item.Status == "inactive" || item.Status == "archived" || item.Status == "draft" {
		RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "This offering is expired or no longer available"})
		return
	}
	if item.ExpiresAt != nil && item.ExpiresAt.Before(time.Now().UTC()) {
		RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "This offering has expired and cannot be ordered"})
		return
	}

	unitPrice := item.Price
	canonicalVariant := strings.TrimSpace(req.VariantLabel)
	var matchedVariant *models.Variant
	if len(item.Variants) > 0 {
		if canonicalVariant == "" {
			v := item.Variants[0]
			matchedVariant = &v
			canonicalVariant = v.Label
			unitPrice = v.Price
		} else {
			for i := range item.Variants {
				v := item.Variants[i]
				if v.Label == canonicalVariant || v.ID == canonicalVariant {
					matchedVariant = &v
					canonicalVariant = v.Label
					unitPrice = v.Price
					break
				}
			}
			if matchedVariant == nil {
				RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid variant selected"})
				return
			}
		}
		if matchedVariant.Stock < req.Quantity {
			RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Insufficient stock for the selected variant"})
			return
		}
	}
	if item.Capacity < req.Quantity {
		RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Insufficient stock or capacity available"})
		return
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
		overlapCount, err := config.GetCollection("records").CountDocuments(r.Context(), bson.M{
			"targetId": targetID,
			"status":   bson.M{"$ne": "cancelled"},
			"checkIn":  bson.M{"$lt": co},
			"checkOut": bson.M{"$gt": ci},
		})
		if err != nil {
			RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to verify date availability"})
			return
		}
		if overlapCount > 0 {
			RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Selected dates overlap an existing reservation"})
			return
		}
		ciPtr, coPtr = &ci, &co
		nights := int(co.Sub(ci).Hours() / 24)
		if nights > 0 {
			if req.Quantity > math.MaxInt/nights {
				RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid quantity or date range"})
				return
			}
			multiplier = nights * req.Quantity
		}
	}

	// Atomically decrement product capacity (and variant stock) to prevent overselling races.
	now := time.Now().UTC()
	decFilter := bson.M{
		"_id":       item.ID,
		"isDeleted": bson.M{"$ne": true},
		"capacity":  bson.M{"$gte": req.Quantity},
		"status":    bson.M{"$nin": []string{"expired", "inactive", "archived", "draft"}},
		"$or": []bson.M{
			{"expiresAt": bson.M{"$exists": false}},
			{"expiresAt": nil},
			{"expiresAt": bson.M{"$gt": now}},
		},
	}
	incDoc := bson.M{"capacity": -req.Quantity}
	if matchedVariant != nil {
		elemMatch := bson.M{
			"stock": bson.M{"$gte": req.Quantity},
		}
		if matchedVariant.ID != "" {
			elemMatch["id"] = matchedVariant.ID
		} else {
			elemMatch["label"] = matchedVariant.Label
		}
		decFilter["variants"] = bson.M{"$elemMatch": elemMatch}
		incDoc["variants.$.stock"] = -req.Quantity
	}
	var updatedItem models.PrimaryItem
	err = config.GetCollection("items").FindOneAndUpdate(
		r.Context(),
		decFilter,
		bson.M{"$inc": incDoc, "$set": bson.M{"updatedAt": now}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updatedItem)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Insufficient stock or offering no longer available"})
			return
		}
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to reserve inventory"})
		return
	}

	userIDHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	userEmail, _ := r.Context().Value(middleware.UserEmailKey).(string)
	userName, _ := r.Context().Value(middleware.UserNameKey).(string)
	uid, err := primitive.ObjectIDFromHex(userIDHex)
	if err != nil {
		restoreInventory(context.Background(), item.ID, canonicalVariant, req.Quantity)
		RespondJSON(w, 401, map[string]interface{}{"success": false, "error": "Invalid authenticated user"})
		return
	}

	// Always compute authoritative total server-side; ignore any client-supplied totalPrice.
	totalPrice := math.Round((unitPrice*float64(multiplier)+item.CleaningFee)*100) / 100

	var rb [4]byte
	if _, err := rand.Read(rb[:]); err != nil {
		restoreInventory(context.Background(), item.ID, canonicalVariant, req.Quantity)
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to generate order reference"})
		return
	}
	rec := models.SecondaryRecord{
		ID:              primitive.NewObjectID(),
		ReferenceCode:   strings.ToUpper(fmt.Sprintf("ORD-%s", hex.EncodeToString(rb[:]))),
		UserID:          uid,
		UserEmail:       userEmail,
		UserName:        userName,
		TargetID:        item.ID,
		TargetTitle:     item.Title,
		VariantLabel:    canonicalVariant,
		Quantity:        req.Quantity,
		UnitPrice:       unitPrice,
		TotalPrice:      totalPrice,
		Guests:          req.Guests,
		CheckIn:         ciPtr,
		CheckOut:        coPtr,
		SlotTime:        strings.TrimSpace(req.SlotTime),
		AppointmentDate: strings.TrimSpace(req.AppointmentDate),
		ShippingAddress: strings.TrimSpace(req.ShippingAddress),
		ResumeURL:       strings.TrimSpace(req.ResumeURL),
		Notes:           strings.TrimSpace(req.Notes),
		AttachmentURL:   strings.TrimSpace(req.AttachmentURL),
		Status:          "confirmed",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if _, err := config.GetCollection("records").InsertOne(r.Context(), rec); err != nil {
		restoreInventory(context.Background(), item.ID, canonicalVariant, req.Quantity)
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to save record"})
		return
	}
	services.InvalidateCatalogCache(r.Context())
	services.RecordTrending(r.Context(), item.ID.Hex(), float64(req.Quantity))
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": rec})
}

func ListMyRecords(w http.ResponseWriter, r *http.Request) {
	userIDHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	uid, err := primitive.ObjectIDFromHex(userIDHex)
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid user ID"})
		return
	}
	cur, err := config.GetCollection("records").Find(r.Context(), bson.M{"userId": uid}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch records"})
		return
	}
	defer cur.Close(r.Context())
	var rows []models.SecondaryRecord
	if err := cur.All(r.Context(), &rows); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to decode records"})
		return
	}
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
	var existing models.SecondaryRecord
	if err := config.GetCollection("records").FindOne(r.Context(), bson.M{"_id": id}).Decode(&existing); err != nil {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Record not found"})
		return
	}
	userIDHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	if existing.UserID.Hex() != userIDHex {
		RespondJSON(w, 403, map[string]interface{}{"success": false, "error": "Not your record"})
		return
	}
	if existing.Status == "completed" || existing.Status == "cancelled" || existing.Status == "shipped" || existing.Status == "delivered" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Cannot cancel a " + existing.Status + " order"})
		return
	}

	// Atomically transition from cancellable status to prevent double-restoring inventory.
	var cancelled models.SecondaryRecord
	err = config.GetCollection("records").FindOneAndUpdate(
		r.Context(),
		bson.M{
			"_id":    id,
			"userId": existing.UserID,
			"status": bson.M{"$nin": []string{"cancelled", "completed", "shipped", "delivered"}},
		},
		bson.M{"$set": bson.M{"status": "cancelled", "updatedAt": time.Now().UTC()}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&cancelled)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Order can no longer be cancelled"})
			return
		}
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to cancel order"})
		return
	}
	restoreInventory(r.Context(), cancelled.TargetID, cancelled.VariantLabel, cancelled.Quantity)
	services.InvalidateCatalogCache(r.Context())
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": cancelled})
}

func AdminStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	itemsCount, _ := config.GetCollection("items").CountDocuments(ctx, bson.M{"isDeleted": bson.M{"$ne": true}})
	recordsCount, _ := config.GetCollection("records").CountDocuments(ctx, bson.M{})
	usersCount, _ := config.GetCollection("users").CountDocuments(ctx, bson.M{})
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": map[string]int64{"items": itemsCount, "records": recordsCount, "users": usersCount}})
}

func AdminListRecords(w http.ResponseWriter, r *http.Request) {
	cur, err := config.GetCollection("records").Find(r.Context(), bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch records"})
		return
	}
	defer cur.Close(r.Context())
	var rows []models.SecondaryRecord
	if err := cur.All(r.Context(), &rows); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to decode records"})
		return
	}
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
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid request body"})
		return
	}
	newStatus := strings.ToLower(strings.TrimSpace(body.Status))
	if newStatus == "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Status is required"})
		return
	}
	var rec models.SecondaryRecord
	if err := config.GetCollection("records").FindOne(r.Context(), bson.M{"_id": id}).Decode(&rec); err != nil {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "Record not found"})
		return
	}
	allowedNext, ok := allowedOrderTransitions[rec.Status]
	if !ok || !allowedNext[newStatus] {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": fmt.Sprintf("Cannot transition order from %s to %s", rec.Status, newStatus)})
		return
	}
	var updated models.SecondaryRecord
	err = config.GetCollection("records").FindOneAndUpdate(
		r.Context(),
		bson.M{"_id": id, "status": rec.Status},
		bson.M{"$set": bson.M{"status": newStatus, "updatedAt": time.Now().UTC()}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updated)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Order status changed concurrently; please refresh and retry"})
			return
		}
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to update order status"})
		return
	}
	if newStatus == "cancelled" {
		restoreInventory(r.Context(), updated.TargetID, updated.VariantLabel, updated.Quantity)
		services.InvalidateCatalogCache(r.Context())
	}
	actor, _ := r.Context().Value(middleware.UserEmailKey).(string)
	role, _ := r.Context().Value(middleware.UserRoleKey).(string)
	logAudit(actor, role, "status_"+newStatus, "order", updated.ReferenceCode)
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": updated})
}

func ListAdminUsers(w http.ResponseWriter, r *http.Request) {
	cur, err := config.GetCollection("users").Find(r.Context(), bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to load users"})
		return
	}
	defer cur.Close(r.Context())
	var users []models.User
	if err := cur.All(r.Context(), &users); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to decode users"})
		return
	}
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
	if _, err := rand.Read(b[:]); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to generate temporary password"})
		return
	}
	rawPw := "Temp@" + hex.EncodeToString(b[:])
	hash, err := bcrypt.GenerateFromPassword([]byte(rawPw), 10)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to secure password"})
		return
	}
	res, err := config.GetCollection("users").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": bson.M{"password": string(hash)}})
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to reset password"})
		return
	}
	if res.MatchedCount == 0 {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "User not found"})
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
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid request body"})
		return
	}
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if name == "" || !isValidEmail(email) {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Valid name and email are required"})
		return
	}
	if msg := validateStrongPassword(req.Password); msg != "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": msg})
		return
	}
	if req.Role != "admin" && req.Role != "super_admin" {
		req.Role = "admin"
	}
	existing, err := config.GetCollection("users").CountDocuments(r.Context(), emailLookupFilter(email))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to verify email availability"})
		return
	}
	if existing > 0 {
		RespondJSON(w, 409, map[string]interface{}{"success": false, "error": "Email already registered"})
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to secure password"})
		return
	}
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to generate admin code"})
		return
	}
	user := models.User{
		ID:        primitive.NewObjectID(),
		UserCode:  strings.ToUpper("ADM" + hex.EncodeToString(b[:])),
		Name:      name,
		Email:     email,
		Password:  string(hash),
		Role:      req.Role,
		CreatedAt: time.Now().UTC(),
	}
	if _, err := config.GetCollection("users").InsertOne(r.Context(), user); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to create admin user"})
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
	actorID, _ := r.Context().Value(middleware.UserIDKey).(string)
	if id.Hex() == actorID {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Cannot delete your own account"})
		return
	}
	res, err := config.GetCollection("users").DeleteOne(r.Context(), bson.M{"_id": id})
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to delete user"})
		return
	}
	if res.DeletedCount == 0 {
		RespondJSON(w, 404, map[string]interface{}{"success": false, "error": "User not found"})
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
	total, err := coll.CountDocuments(r.Context(), bson.M{})
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to count audit logs"})
		return
	}
	skip := int64((page - 1) * limit)
	cur, err := coll.Find(r.Context(), bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}, {Key: "_id", Value: 1}}).SetSkip(skip).SetLimit(int64(limit)))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch audit logs"})
		return
	}
	defer cur.Close(r.Context())
	var logs []models.AuditLog
	if err := cur.All(r.Context(), &logs); err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to decode audit logs"})
		return
	}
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
	r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid upload payload or file exceeds 12MB limit"})
		return
	}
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
