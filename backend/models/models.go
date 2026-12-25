package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	UserCode  string             `bson:"userCode" json:"userCode"`
	Name      string             `bson:"name" json:"name"`
	Email     string             `bson:"email" json:"email"`
	Password  string             `bson:"password,omitempty" json:"-"`
	Role      string             `bson:"role" json:"role"`
	AvatarURL string             `bson:"avatarUrl,omitempty" json:"avatarUrl,omitempty"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}

type Variant struct {
	ID    string  `bson:"id" json:"id"`
	Label string  `bson:"label" json:"label"`
	Price float64 `bson:"price" json:"price"`
	Stock int     `bson:"stock" json:"stock"`
}

type Lesson struct {
	ID       string `bson:"id" json:"id"`
	Title    string `bson:"title" json:"title"`
	Duration string `bson:"duration" json:"duration"`
	Summary  string `bson:"summary" json:"summary"`
}

type QuizQuestion struct {
	Prompt        string   `bson:"prompt" json:"prompt"`
	Options       []string `bson:"options" json:"options"`
	CorrectOption int      `bson:"correctOption" json:"correctOption"`
}

type PrimaryItem struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Slug            string             `bson:"slug" json:"slug"`
	Title           string             `bson:"title" json:"title"`
	Subtitle        string             `bson:"subtitle" json:"subtitle"`
	Description     string             `bson:"description" json:"description"`
	Category        string             `bson:"category" json:"category"`
	Price           float64            `bson:"price" json:"price"`
	Capacity        int                `bson:"capacity" json:"capacity"`
	Rating          float64            `bson:"rating" json:"rating"`
	RatingCount     int                `bson:"ratingCount" json:"ratingCount"`
	ImageURL        string             `bson:"imageUrl,omitempty" json:"imageUrl,omitempty"`
	Status          string             `bson:"status" json:"status"`
	Location        string             `bson:"location,omitempty" json:"location,omitempty"`
	Gallery         []string           `bson:"gallery,omitempty" json:"gallery,omitempty"`
	Amenities       []string           `bson:"amenities,omitempty" json:"amenities,omitempty"`
	CleaningFee     float64            `bson:"cleaningFee,omitempty" json:"cleaningFee,omitempty"`
	DoctorName      string             `bson:"doctorName,omitempty" json:"doctorName,omitempty"`
	ScheduleDate    string             `bson:"scheduleDate,omitempty" json:"scheduleDate,omitempty"`
	Slots           []string           `bson:"slots,omitempty" json:"slots,omitempty"`
	ExperienceLevel string             `bson:"experienceLevel,omitempty" json:"experienceLevel,omitempty"`
	SalaryRange     string             `bson:"salaryRange,omitempty" json:"salaryRange,omitempty"`
	InstructorName  string             `bson:"instructorName,omitempty" json:"instructorName,omitempty"`
	Variants        []Variant          `bson:"variants,omitempty" json:"variants,omitempty"`
	Lessons         []Lesson           `bson:"lessons,omitempty" json:"lessons,omitempty"`
	Quiz            []QuizQuestion     `bson:"quiz,omitempty" json:"quiz,omitempty"`
	ExpiresAt       *time.Time         `bson:"expiresAt,omitempty" json:"expiresAt,omitempty"`
	OwnerID         primitive.ObjectID `bson:"ownerId,omitempty" json:"ownerId,omitempty"`
	IsDeleted       bool               `bson:"isDeleted" json:"isDeleted"`
	CreatedAt       time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type SecondaryRecord struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	ReferenceCode    string             `bson:"referenceCode" json:"referenceCode"`
	UserID           primitive.ObjectID `bson:"userId" json:"userId"`
	UserEmail        string             `bson:"userEmail" json:"userEmail"`
	UserName         string             `bson:"userName" json:"userName"`
	TargetID         primitive.ObjectID `bson:"targetId" json:"targetId"`
	TargetTitle      string             `bson:"targetTitle" json:"targetTitle"`
	VariantLabel     string             `bson:"variantLabel,omitempty" json:"variantLabel,omitempty"`
	Quantity         int                `bson:"quantity" json:"quantity"`
	UnitPrice        float64            `bson:"unitPrice" json:"unitPrice"`
	TotalPrice       float64            `bson:"totalPrice" json:"totalPrice"`
	CheckIn          *time.Time         `bson:"checkIn,omitempty" json:"checkIn,omitempty"`
	CheckOut         *time.Time         `bson:"checkOut,omitempty" json:"checkOut,omitempty"`
	Guests           int                `bson:"guests,omitempty" json:"guests,omitempty"`
	SlotTime         string             `bson:"slotTime,omitempty" json:"slotTime,omitempty"`
	AppointmentDate  string             `bson:"appointmentDate,omitempty" json:"appointmentDate,omitempty"`
	ShippingAddress  string             `bson:"shippingAddress,omitempty" json:"shippingAddress,omitempty"`
	ResumeURL        string             `bson:"resumeUrl,omitempty" json:"resumeUrl,omitempty"`
	Notes            string             `bson:"notes,omitempty" json:"notes,omitempty"`
	AttachmentURL    string             `bson:"attachmentUrl,omitempty" json:"attachmentUrl,omitempty"`
	Status           string             `bson:"status" json:"status"`
	CompletedLessons []string           `bson:"completedLessons,omitempty" json:"completedLessons,omitempty"`
	Progress         int                `bson:"progress" json:"progress"`
	QuizScore        int                `bson:"quizScore" json:"quizScore"`
	QuizSubmitted    bool               `bson:"quizSubmitted" json:"quizSubmitted"`
	CreatedAt        time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt        time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type AuditLog struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	ActorEmail string             `bson:"actorEmail" json:"actorEmail"`
	ActorRole  string             `bson:"actorRole" json:"actorRole"`
	Action     string             `bson:"action" json:"action"`
	Resource   string             `bson:"resource" json:"resource"`
	Details    string             `bson:"details,omitempty" json:"details,omitempty"`
	CreatedAt  time.Time          `bson:"createdAt" json:"createdAt"`
}