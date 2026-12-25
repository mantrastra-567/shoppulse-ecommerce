package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mantrastra-567/shoppulse-ecommerce/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func ptrTime(t time.Time) *time.Time { return &t }

func defaultVariants(basePrice float64, cap int) []models.Variant {
	second := basePrice + 15
	if basePrice == 0 {
		second = 0
	}
	return []models.Variant{
		{ID: "std", Label: "Standard", Price: basePrice, Stock: cap},
		{ID: "pro", Label: "Plus / Priority", Price: second, Stock: cap},
	}
}

func defaultLessons(title string) []models.Lesson {
	return []models.Lesson{
		{ID: "l1", Title: "1. Introduction to " + title, Duration: "12 min", Summary: "Core concepts, setup, and real-world walkthrough."},
		{ID: "l2", Title: "2. Applied Lab & Edge Cases", Duration: "18 min", Summary: "Hands-on debugging, state transitions, and verification."},
		{ID: "l3", Title: "3. Production Checklist", Duration: "15 min", Summary: "Validation, caching, and final review."},
	}
}

func defaultQuiz(title string) []models.QuizQuestion {
	return []models.QuizQuestion{
		{Prompt: "Which HTTP status code indicates a malformed resource ID in " + title + "?", Options: []string{"200 OK", "400 Bad Request", "404 Not Found", "500 Internal Server Error"}, CorrectOption: 1},
		{Prompt: "What should happen when Redis is temporarily unavailable?", Options: []string{"Panic immediately", "Degrade gracefully to MongoDB", "Return empty JSON forever", "Disable authentication"}, CorrectOption: 1},
		{Prompt: "Where should server-side pricing and ownership checks run?", Options: []string{"Browser localStorage", "CSS styles", "Backend API handlers", "Client query params"}, CorrectOption: 2},
	}
}

func EnsureSeeded(ctx context.Context, db *mongo.Database) error {
	count, err := db.Collection("items").CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("[Seed] Empty database detected — seeding competition fixtures...")
	return SeedAll(ctx, db, false)
}

func SeedAll(ctx context.Context, db *mongo.Database, reset bool) error {
	if reset {
		for _, col := range []string{"users", "items", "records", "audit_logs"} {
			if err := db.Collection(col).Drop(ctx); err != nil {
				return err
			}
		}
	}

	now := time.Now().UTC()
	userHash, err := bcrypt.GenerateFromPassword([]byte("DemoUser@123"), 10)
	if err != nil {
		return err
	}
	adminHash, err := bcrypt.GenerateFromPassword([]byte("DemoAdmin@123"), 10)
	if err != nil {
		return err
	}
	superHash, err := bcrypt.GenerateFromPassword([]byte("SuperAdmin@123"), 10)
	if err != nil {
		return err
	}

	users := []models.User{
		{ID: primitive.NewObjectID(), UserCode: "CUST001", Name: "Demo Customer", Email: "user@demo.local", Password: string(userHash), Role: "customer", CreatedAt: now},
		{ID: primitive.NewObjectID(), UserCode: "CUST002", Name: "Alice Sharma", Email: "alice@demo.local", Password: string(userHash), Role: "customer", CreatedAt: now},
		{ID: primitive.NewObjectID(), UserCode: "ADM001", Name: "Operations Admin", Email: "admin@demo.local", Password: string(adminHash), Role: "admin", CreatedAt: now},
		{ID: primitive.NewObjectID(), UserCode: "SUP001", Name: "Super Admin", Email: "superadmin@demo.local", Password: string(superHash), Role: "super_admin", CreatedAt: now},
	}
	for _, u := range users {
		if _, err := db.Collection("users").UpdateOne(
			ctx,
			bson.M{"email": u.Email},
			bson.M{"$setOnInsert": u},
			options.Update().SetUpsert(true),
		); err != nil {
			return err
		}
	}

	items := []models.PrimaryItem{
		{Slug: "product-01", Title: "Pulse ANC Wireless Headphones", Subtitle: "Electronics Series", Description: "Active noise cancellation with 40h battery life", Category: "Electronics", Price: 149.00, Capacity: 28, Rating: 4.9, RatingCount: 11, ImageURL: "/samples/item-01.svg", Status: "active", Location: "Electronics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-01.svg", "/samples/item-02.svg", "/samples/item-03.svg"}, Variants: defaultVariants(149.00, 28), CreatedAt: now.Add(-time.Duration(1) * time.Hour), UpdatedAt: now},
		{Slug: "product-02", Title: "Chrono Mechanical Keyboard", Subtitle: "Electronics Series", Description: "Hot-swappable 75% aluminum tactile keyboard", Category: "Electronics", Price: 129.00, Capacity: 15, Rating: 4.8, RatingCount: 12, ImageURL: "/samples/item-02.svg", Status: "active", Location: "Electronics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-02.svg", "/samples/item-03.svg", "/samples/item-04.svg"}, Variants: defaultVariants(129.00, 15), CreatedAt: now.Add(-time.Duration(2) * time.Hour), UpdatedAt: now},
		{Slug: "product-03", Title: "Volt GaN 100W Charger", Subtitle: "Electronics Series", Description: "Triple-port USB-C fast travel adapter", Category: "Electronics", Price: 59.00, Capacity: 40, Rating: 4.8, RatingCount: 13, ImageURL: "/samples/item-03.svg", Status: "active", Location: "Electronics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-03.svg", "/samples/item-04.svg", "/samples/item-05.svg"}, Variants: defaultVariants(59.00, 40), CreatedAt: now.Add(-time.Duration(3) * time.Hour), UpdatedAt: now},
		{Slug: "product-04", Title: "Lumen 4K Webcam Pro", Subtitle: "Electronics Series", Description: "Auto-framing HDR studio desk camera", Category: "Electronics", Price: 99.00, Capacity: 22, Rating: 4.6, RatingCount: 14, ImageURL: "/samples/item-04.svg", Status: "active", Location: "Electronics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-04.svg", "/samples/item-05.svg", "/samples/item-06.svg"}, Variants: defaultVariants(99.00, 22), CreatedAt: now.Add(-time.Duration(4) * time.Hour), UpdatedAt: now},
		{Slug: "product-05", Title: "Aero Earbuds Studio", Subtitle: "Electronics Series", Description: "Low-latency spatial audio wireless buds", Category: "Electronics", Price: 89.00, Capacity: 35, Rating: 4.5, RatingCount: 15, ImageURL: "/samples/item-05.svg", Status: "active", Location: "Electronics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-05.svg", "/samples/item-06.svg", "/samples/item-07.svg"}, Variants: defaultVariants(89.00, 35), CreatedAt: now.Add(-time.Duration(5) * time.Hour), UpdatedAt: now},
		{Slug: "product-06", Title: "Nano SSD 1TB Pocket Drive", Subtitle: "Electronics Series", Description: "1050MB/s rugged aluminum NVMe enclosure", Category: "Electronics", Price: 109.00, Capacity: 18, Rating: 4.7, RatingCount: 16, ImageURL: "/samples/item-06.svg", Status: "active", Location: "Electronics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-06.svg", "/samples/item-07.svg", "/samples/item-08.svg"}, Variants: defaultVariants(109.00, 18), CreatedAt: now.Add(-time.Duration(6) * time.Hour), UpdatedAt: now},
		{Slug: "product-07", Title: "Nova Heavyweight Hoodie", Subtitle: "Apparel Series", Description: "420gsm combed cotton minimalist pullover", Category: "Apparel", Price: 68.00, Capacity: 50, Rating: 4.7, RatingCount: 17, ImageURL: "/samples/item-07.svg", Status: "active", Location: "Apparel", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-07.svg", "/samples/item-08.svg", "/samples/item-09.svg"}, Variants: defaultVariants(68.00, 50), CreatedAt: now.Add(-time.Duration(7) * time.Hour), UpdatedAt: now},
		{Slug: "product-08", Title: "Kinetic Tech Jogger", Subtitle: "Apparel Series", Description: "Four-way stretch water-repellent trousers", Category: "Apparel", Price: 74.00, Capacity: 30, Rating: 4.6, RatingCount: 18, ImageURL: "/samples/item-08.svg", Status: "active", Location: "Apparel", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-08.svg", "/samples/item-09.svg", "/samples/item-10.svg"}, Variants: defaultVariants(74.00, 30), CreatedAt: now.Add(-time.Duration(8) * time.Hour), UpdatedAt: now},
		{Slug: "product-09", Title: "Merino Crewneck Tee", Subtitle: "Apparel Series", Description: "Breathable odor-resistant merino wool tee", Category: "Apparel", Price: 42.00, Capacity: 65, Rating: 4.4, RatingCount: 19, ImageURL: "/samples/item-09.svg", Status: "active", Location: "Apparel", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-09.svg", "/samples/item-10.svg", "/samples/item-11.svg"}, Variants: defaultVariants(42.00, 65), CreatedAt: now.Add(-time.Duration(9) * time.Hour), UpdatedAt: now},
		{Slug: "product-10", Title: "Apex Windbreaker Shell", Subtitle: "Apparel Series", Description: "Packable ripstop weatherproof jacket", Category: "Apparel", Price: 115.00, Capacity: 19, Rating: 4.8, RatingCount: 20, ImageURL: "/samples/item-10.svg", Status: "active", Location: "Apparel", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-10.svg", "/samples/item-11.svg", "/samples/item-12.svg"}, Variants: defaultVariants(115.00, 19), CreatedAt: now.Add(-time.Duration(10) * time.Hour), UpdatedAt: now},
		{Slug: "product-11", Title: "Vertex Ribbed Beanie", Subtitle: "Apparel Series", Description: "Soft organic cotton cold-weather knit", Category: "Apparel", Price: 24.00, Capacity: 80, Rating: 4.3, RatingCount: 21, ImageURL: "/samples/item-11.svg", Status: "active", Location: "Apparel", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-11.svg", "/samples/item-12.svg", "/samples/item-13.svg"}, Variants: defaultVariants(24.00, 80), CreatedAt: now.Add(-time.Duration(11) * time.Hour), UpdatedAt: now},
		{Slug: "product-12", Title: "Stride Performance Socks 3-Pack", Subtitle: "Apparel Series", Description: "Cushioned arch-support athletic crew socks", Category: "Apparel", Price: 18.00, Capacity: 120, Rating: 4.5, RatingCount: 22, ImageURL: "/samples/item-12.svg", Status: "active", Location: "Apparel", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-12.svg", "/samples/item-13.svg", "/samples/item-14.svg"}, Variants: defaultVariants(18.00, 120), CreatedAt: now.Add(-time.Duration(12) * time.Hour), UpdatedAt: now},
		{Slug: "product-13", Title: "Orbit MagSafe Desk Stand", Subtitle: "Accessories Series", Description: "Weighted machined aluminum phone dock", Category: "Accessories", Price: 39.00, Capacity: 45, Rating: 4.7, RatingCount: 23, ImageURL: "/samples/item-13.svg", Status: "active", Location: "Accessories", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-13.svg", "/samples/item-14.svg", "/samples/item-15.svg"}, Variants: defaultVariants(39.00, 45), CreatedAt: now.Add(-time.Duration(13) * time.Hour), UpdatedAt: now},
		{Slug: "product-14", Title: "Nomad Weatherproof Sling", Subtitle: "Accessories Series", Description: "6L ballistic nylon everyday crossbody bag", Category: "Accessories", Price: 64.00, Capacity: 25, Rating: 4.8, RatingCount: 24, ImageURL: "/samples/item-14.svg", Status: "active", Location: "Accessories", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-14.svg", "/samples/item-15.svg", "/samples/item-16.svg"}, Variants: defaultVariants(64.00, 25), CreatedAt: now.Add(-time.Duration(14) * time.Hour), UpdatedAt: now},
		{Slug: "product-15", Title: "Carbon RFID Slim Wallet", Subtitle: "Accessories Series", Description: "Minimalist anodized cardholder with pull-tab", Category: "Accessories", Price: 34.00, Capacity: 60, Rating: 4.5, RatingCount: 25, ImageURL: "/samples/item-15.svg", Status: "active", Location: "Accessories", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-15.svg", "/samples/item-16.svg", "/samples/item-17.svg"}, Variants: defaultVariants(34.00, 60), CreatedAt: now.Add(-time.Duration(15) * time.Hour), UpdatedAt: now},
		{Slug: "product-16", Title: "Kevlar Braided USB-C Cable", Subtitle: "Accessories Series", Description: "2m 240W aramid-reinforced fast cable", Category: "Accessories", Price: 19.00, Capacity: 90, Rating: 4.6, RatingCount: 26, ImageURL: "/samples/item-16.svg", Status: "active", Location: "Accessories", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-16.svg", "/samples/item-17.svg", "/samples/item-18.svg"}, Variants: defaultVariants(19.00, 90), CreatedAt: now.Add(-time.Duration(16) * time.Hour), UpdatedAt: now},
		{Slug: "product-17", Title: "Titanium Key Organizer", Subtitle: "Accessories Series", Description: "Silent modular key stack with pocket clip", Category: "Accessories", Price: 29.00, Capacity: 55, Rating: 4.4, RatingCount: 27, ImageURL: "/samples/item-17.svg", Status: "active", Location: "Accessories", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-17.svg", "/samples/item-18.svg", "/samples/item-19.svg"}, Variants: defaultVariants(29.00, 55), CreatedAt: now.Add(-time.Duration(17) * time.Hour), UpdatedAt: now},
		{Slug: "product-18", Title: "Free Promo Sticker Pack", Subtitle: "Accessories Series", Description: "Zero-price promotional ShopPulse vinyl decals", Category: "Accessories", Price: 0.00, Capacity: 100, Rating: 4.2, RatingCount: 28, ImageURL: "/samples/item-18.svg", Status: "active", Location: "Accessories", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-18.svg", "/samples/item-19.svg", "/samples/item-20.svg"}, Variants: defaultVariants(0.00, 100), CreatedAt: now.Add(-time.Duration(18) * time.Hour), UpdatedAt: now},
		{Slug: "product-19", Title: "Aura Monitor Light Bar", Subtitle: "Workspace Series", Description: "Asymmetric anti-glare desk task lamp", Category: "Workspace", Price: 54.00, Capacity: 33, Rating: 4.7, RatingCount: 29, ImageURL: "/samples/item-19.svg", Status: "active", Location: "Workspace", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-19.svg", "/samples/item-20.svg", "/samples/item-21.svg"}, Variants: defaultVariants(54.00, 33), CreatedAt: now.Add(-time.Duration(19) * time.Hour), UpdatedAt: now},
		{Slug: "product-20", Title: "Elevate Laptop Riser", Subtitle: "Workspace Series", Description: "Ergonomic foldable CNC aluminum stand", Category: "Workspace", Price: 48.00, Capacity: 42, Rating: 4.6, RatingCount: 30, ImageURL: "/samples/item-20.svg", Status: "active", Location: "Workspace", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-20.svg", "/samples/item-21.svg", "/samples/item-22.svg"}, Variants: defaultVariants(48.00, 42), CreatedAt: now.Add(-time.Duration(20) * time.Hour), UpdatedAt: now},
		{Slug: "product-21", Title: "Felt Wool Desk Mat", Subtitle: "Workspace Series", Description: "900x400mm merino felt keyboard surface", Category: "Workspace", Price: 36.00, Capacity: 48, Rating: 4.5, RatingCount: 31, ImageURL: "/samples/item-21.svg", Status: "active", Location: "Workspace", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-21.svg", "/samples/item-22.svg", "/samples/item-23.svg"}, Variants: defaultVariants(36.00, 48), CreatedAt: now.Add(-time.Duration(21) * time.Hour), UpdatedAt: now},
		{Slug: "product-22", Title: "Modular Cable Tray", Subtitle: "Workspace Series", Description: "Under-desk steel power strip organizer", Category: "Workspace", Price: 44.00, Capacity: 27, Rating: 4.3, RatingCount: 32, ImageURL: "/samples/item-22.svg", Status: "active", Location: "Workspace", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-22.svg", "/samples/item-23.svg", "/samples/item-24.svg"}, Variants: defaultVariants(44.00, 27), CreatedAt: now.Add(-time.Duration(22) * time.Hour), UpdatedAt: now},
		{Slug: "product-23", Title: "Studio Ceramic Mug", Subtitle: "Workspace Series", Description: "Double-wall insulated matte desk tumbler", Category: "Workspace", Price: 26.00, Capacity: 70, Rating: 4.8, RatingCount: 33, ImageURL: "/samples/item-23.svg", Status: "active", Location: "Workspace", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-23.svg", "/samples/item-24.svg", "/samples/item-01.svg"}, Variants: defaultVariants(26.00, 70), CreatedAt: now.Add(-time.Duration(23) * time.Hour), UpdatedAt: now},
		{Slug: "product-24", Title: "Limited Edition Archive Tee", Subtitle: "Apparel Series", Description: "Out-of-stock zero inventory collector tee", Category: "Apparel", Price: 55.00, Capacity: 0, Rating: 4.1, RatingCount: 34, ImageURL: "/samples/item-24.svg", Status: "active", Location: "Apparel", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Gallery: []string{"/samples/item-24.svg", "/samples/item-01.svg", "/samples/item-02.svg"}, Variants: defaultVariants(55.00, 0), CreatedAt: now.Add(-time.Duration(24) * time.Hour), UpdatedAt: now},
		{Slug: "product-25", Title: "Expired Flash Sale Speaker", Subtitle: "Electronics Series", Description: "Past promo deadline audio unit", Category: "Electronics", Price: 79.00, Capacity: 12, Rating: 4.0, RatingCount: 35, ImageURL: "/samples/item-25.svg", Status: "expired", Location: "Electronics", ExpiresAt: ptrTime(now.AddDate(0, 0, -7)), Gallery: []string{"/samples/item-25.svg", "/samples/item-02.svg", "/samples/item-03.svg"}, Variants: defaultVariants(79.00, 12), CreatedAt: now.Add(-time.Duration(25) * time.Hour), UpdatedAt: now},
		{Slug: "product-26", Title: "Precision Aluminum Mousepad", Subtitle: "Workspace Series", Description: "Micro-textured hard anodized gaming pad", Category: "Workspace", Price: 45.00, Capacity: 31, Rating: 4.4, RatingCount: 36, ImageURL: "", Status: "active", Location: "Workspace", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Variants: defaultVariants(45.00, 31), CreatedAt: now.Add(-time.Duration(26) * time.Hour), UpdatedAt: now},
	}

	for _, item := range items {
		if _, err := db.Collection("items").UpdateOne(
			ctx,
			bson.M{"slug": item.Slug},
			bson.M{"$setOnInsert": item},
			options.Update().SetUpsert(true),
		); err != nil {
			return err
		}
	}

	var demoUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "user@demo.local"}).Decode(&demoUser)
	var aliceUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "alice@demo.local"}).Decode(&aliceUser)

	cur, err := db.Collection("items").Find(ctx, bson.M{}, options.Find().SetLimit(8))
	if err != nil {
		return err
	}
	var seededItems []models.PrimaryItem
	if cur != nil {
		_ = cur.All(ctx, &seededItems)
		cur.Close(ctx)
	}

	statuses := []string{"pending", "confirmed", "cancelled", "completed", "pending", "confirmed", "completed", "cancelled"}
	for i, it := range seededItems {
		ref := fmt.Sprintf("ORD-%04d", 1001+i)
		u := demoUser
		if i%2 == 1 {
			u = aliceUser
		}
		ci := now.AddDate(0, 0, i+1)
		co := now.AddDate(0, 0, i+3)
		score := 2
		if i == 2 {
			score = 0
		} else if i%2 == 1 {
			score = 3
		}
		rec := models.SecondaryRecord{
			ID:            primitive.NewObjectID(),
			ReferenceCode: ref,
			UserID:        u.ID,
			UserEmail:     u.Email,
			UserName:      u.Name,
			TargetID:      it.ID,
			TargetTitle:   it.Title,
			VariantLabel:  "Standard",
			Quantity:      1,
			UnitPrice:     it.Price,
			TotalPrice:    it.Price,
			CheckIn:       &ci,
			CheckOut:      &co,
			Status:        statuses[i%len(statuses)],
			Progress:      (i % 3) * 33,
			QuizScore:     score,
			QuizSubmitted: i%2 == 0,
			CreatedAt:     now.Add(-time.Duration(i+1) * time.Hour),
			UpdatedAt:     now,
		}
		if _, err := db.Collection("records").UpdateOne(
			ctx,
			bson.M{"referenceCode": ref},
			bson.M{"$setOnInsert": rec},
			options.Update().SetUpsert(true),
		); err != nil {
			return err
		}
	}

	auditCount, err := db.Collection("audit_logs").CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	if auditCount == 0 {
		logs := make([]interface{}, 0, 26)
		for i := 1; i <= 26; i++ {
			logs = append(logs, models.AuditLog{
				ID:         primitive.NewObjectID(),
				ActorEmail: "admin@demo.local",
				ActorRole:  "admin",
				Action:     fmt.Sprintf("seed_event_%02d", i),
				Resource:   "product",
				Details:    fmt.Sprintf("Seeded audit fixture #%02d", i),
				CreatedAt:  now.Add(-time.Duration(i) * time.Minute),
			})
		}
		if _, err := db.Collection("audit_logs").InsertMany(ctx, logs); err != nil {
			return err
		}
	}

	log.Printf("[Seed] Ready: %d items, 4 accounts, %d audit logs", len(items), 26)
	return nil
}