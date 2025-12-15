# Chapter 25: Notification Service

## Learning Objectives

By the end of this chapter, you will:
- Build a Notification microservice supporting email, SMS, and push notifications
- Implement template-based notifications
- Handle user preferences and opt-outs
- Prevent duplicate notifications
- Structure a multi-channel notification system

## Introduction

The Notification Service handles all communication with users: order confirmations, shipping updates, marketing emails, and more. It must be reliable, respect user preferences, and prevent spam.

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                   Notification Service                          │
├─────────────────────────────────────────────────────────────────┤
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐      │
│  │  HTTP/gRPC   │    │   Message    │    │   Scheduler  │      │
│  │   Handler    │    │   Consumer   │    │   (Cron)     │      │
│  └──────┬───────┘    └──────┬───────┘    └──────┬───────┘      │
│         │                   │                   │               │
│         └──────────┬────────┴───────────────────┘               │
│                    │                                            │
│         ┌──────────▼───────────┐                               │
│         │ Notification Service │                               │
│         └──────────┬───────────┘                               │
│                    │                                            │
│    ┌───────────────┼───────────────┐                           │
│    ▼               ▼               ▼                            │
│  Email          SMS             Push                            │
│ Provider      Provider        Provider                          │
│ (SendGrid)    (Twilio)       (Firebase)                         │
└─────────────────────────────────────────────────────────────────┘
```

## Notification Types

| Type | Use Cases | Provider |
|------|-----------|----------|
| Email | Order confirmation, shipping, marketing | SendGrid |
| SMS | OTP, delivery alerts | Twilio |
| Push | Real-time alerts, promotions | Firebase |

## Repository Layer

```go
type Notification struct {
    ID          string
    UserID      string
    Type        string            // email, sms, push
    Channel     string            // transactional, marketing
    TemplateID  string
    Subject     string
    Body        string
    Data        map[string]string
    Status      string            // pending, sent, delivered, failed
    Error       string
    CreatedAt   time.Time
    SentAt      *time.Time
    DeliveredAt *time.Time
    ReadAt      *time.Time
}

type UserPreference struct {
    UserID              string
    EmailEnabled        bool
    SMSEnabled          bool
    PushEnabled         bool
    MarketingEnabled    bool
    OrderUpdates        bool
    WeeklyDigest        bool
}
```

## Provider Abstraction

```go
type EmailProvider interface {
    SendEmail(ctx context.Context, input *SendEmailInput) (messageID string, err error)
}

type SMSProvider interface {
    SendSMS(ctx context.Context, input *SendSMSInput) (messageID string, err error)
}

type PushProvider interface {
    SendPush(ctx context.Context, input *SendPushInput) error
}
```

## Deduplication

Prevent sending the same notification twice:

```go
func (s *NotificationService) SendEmail(ctx context.Context, input *SendEmailInput) (*SendEmailResult, error) {
    // Generate dedup key from content
    dedupKey := s.generateDedupKey("email", input.To, input.Subject)
    
    // Check if already sent
    isDup, _ := s.repo.CheckDuplicate(ctx, dedupKey)
    if isDup {
        s.logger.Warn("Duplicate email detected, skipping", "to", input.To)
        return nil, fmt.Errorf("duplicate notification")
    }
    
    // Send email...
    
    // Mark as sent with TTL (e.g., 24 hours)
    s.repo.MarkAsSent(ctx, dedupKey, 24*time.Hour)
    
    return result, nil
}

func (s *NotificationService) generateDedupKey(notifType, recipient, content string) string {
    hash := sha256.Sum256([]byte(notifType + recipient + content))
    return fmt.Sprintf("%x", hash[:16])
}
```

## User Preferences

Respect user opt-outs:

```go
func (s *NotificationService) SendEmail(ctx context.Context, input *SendEmailInput) (*SendEmailResult, error) {
    // Check user preferences for marketing emails
    if input.UserID != "" && input.Channel == "marketing" {
        prefs, _ := s.repo.GetUserPreference(ctx, input.UserID)
        if prefs != nil && !prefs.MarketingEnabled {
            return nil, fmt.Errorf("user has opted out of marketing emails")
        }
    }
    
    // Proceed with sending...
}
```

## Template System

```go
type Template struct {
    ID        string
    Name      string   // "order_confirmation", "shipping_update"
    Type      string   // email, sms
    Subject   string
    Body      string   // HTML with {{.Variables}}
    Variables []string
}

func (s *NotificationService) processTemplate(templateStr string, data map[string]string) string {
    tpl, err := template.New("notification").Parse(templateStr)
    if err != nil {
        return templateStr
    }

    var buf bytes.Buffer
    if err := tpl.Execute(&buf, data); err != nil {
        return templateStr
    }

    return buf.String()
}
```

### Example Template

```html
<!-- order_confirmation template -->
<h1>Order Confirmed!</h1>
<p>Thank you for your order, {{.FirstName}}!</p>
<p>Order Number: <strong>{{.OrderNumber}}</strong></p>
<p>Total: ${{.Total}}</p>
<a href="{{.OrderURL}}">View Order Details</a>
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /api/v1/notifications/email | Send email |
| POST | /api/v1/notifications/sms | Send SMS |
| POST | /api/v1/notifications/push | Send push notification |
| GET | /api/v1/notifications/{id} | Get notification |
| GET | /api/v1/notifications | List notifications |
| POST | /api/v1/notifications/mark-read | Mark as read |
| GET | /api/v1/notifications/unread-count | Get unread count |
| GET | /api/v1/preferences/{userID} | Get user preferences |
| PUT | /api/v1/preferences/{userID} | Save user preferences |

## Testing

```bash
# Send a transactional email
curl -X POST http://localhost:8084/api/v1/notifications/email \
  -H "Content-Type: application/json" \
  -d '{
    "to": "user@example.com",
    "user_id": "user-123",
    "template_id": "order_confirmation",
    "template_data": {
      "FirstName": "John",
      "OrderNumber": "ORD-12345",
      "Total": "99.99"
    },
    "channel": "transactional"
  }'

# Get user preferences
curl http://localhost:8084/api/v1/preferences/user-123

# Update preferences
curl -X PUT http://localhost:8084/api/v1/preferences/user-123 \
  -H "Content-Type: application/json" \
  -d '{
    "email_enabled": true,
    "sms_enabled": false,
    "push_enabled": true,
    "marketing_enabled": false
  }'
```

## Best Practices

1. **Always check preferences**: Respect user opt-outs
2. **Implement deduplication**: Prevent spam
3. **Use queues for bulk**: Don't overload providers
4. **Track delivery status**: Use webhooks from providers
5. **Log (non-sensitive) data**: For debugging and analytics
6. **Rate limit**: Per user and globally
7. **Graceful degradation**: Queue if provider is down

## Exercises

1. **Add bulk email**: Implement batch sending with rate limiting
2. **Implement webhooks**: Handle delivery status from SendGrid/Twilio
3. **Add scheduling**: Schedule notifications for future delivery
4. **Build digest system**: Aggregate notifications into daily/weekly digests

## Summary

In this chapter, we built a Notification Service that:
- Supports multiple channels (email, SMS, push)
- Uses templates for consistent messaging
- Respects user preferences and opt-outs
- Prevents duplicate notifications
- Tracks notification status

## Next Steps

In Chapter 26, we'll cover Docker and Kubernetes deployment for our microservices.

