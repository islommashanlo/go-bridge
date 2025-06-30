# JWT Authorization Guide

## Overview

The go-bridge uses JWT (JSON Web Tokens) for WebSocket authentication. This provides secure, stateless authentication for real-time connections.

## How It Works

### 1. JWT Token Format

Your JWT tokens should contain:
```json
{
  "user_code": "user123",
  "exp": 1703123456,
  "iat": 1703120000,
  "iss": "your-app"
}
```

**Required Claims:**
- `user_code`: Unique identifier for the user (string)
- `exp`: Expiration time (Unix timestamp)
- `iat`: Issued at time (Unix timestamp)

### 2. Token Submission Methods

The bridge accepts JWT tokens in two ways:

#### Method 1: Authorization Header
```javascript
const ws = new WebSocket("ws://localhost:8080/ws", {
  headers: {
    "Authorization": "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
});
```

#### Method 2: Query Parameter
```javascript
const ws = new WebSocket("ws://localhost:8080/ws?token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...");
```

### 3. Authentication Flow

```go
// 1. Extract token from request
var tokenStr string
if authHeader := r.Header.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
    tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
}
if tokenStr == "" {
    tokenStr = r.URL.Query().Get("token")
}

// 2. Validate token
token, err := auth.Validate(tokenStr)
if err != nil {
    http.Error(w, "invalid JWT", http.StatusUnauthorized)
    return
}

// 3. Extract user information
var userCode string
if claims, ok := token.Claims.(jwt.MapClaims); ok {
    if v, ok := claims["user_code"].(string); ok {
        userCode = v
    }
}

// 4. Create authenticated WebSocket connection
client := &Client{
    userCode: userCode,  // <- User info attached to connection
    // ... other fields
}
```

## Configuration

### Environment Variables

```bash
# Required: Secret for JWT signing/validation
JWT_SECRET=your-super-secret-key-here

# Optional: For development
JWT_SECRET=devsecret
```

### Production Security

```bash
# Generate a secure secret
openssl rand -base64 32

# Set in production
export JWT_SECRET="your-generated-secret"
```

## Creating JWT Tokens

### Using jwt-cli (Recommended for testing)

```bash
# Install jwt-cli
npm install -g jsonwebtoken-cli

# Create a token
jwt sign --secret devsecret '{"user_code":"user123","exp":1703123456}'
```

### Using Node.js

```javascript
const jwt = require('jsonwebtoken');

const token = jwt.sign(
  {
    user_code: 'user123',
    exp: Math.floor(Date.now() / 1000) + (60 * 60), // 1 hour
    iat: Math.floor(Date.now() / 1000)
  },
  'devsecret'
);

console.log(token);
```

### Using Python

```python
import jwt
import time

payload = {
    'user_code': 'user123',
    'exp': int(time.time()) + 3600,  # 1 hour
    'iat': int(time.time())
}

token = jwt.encode(payload, 'devsecret', algorithm='HS256')
print(token)
```

## Frontend Integration

### JavaScript Example

```javascript
// 1. Get JWT token from your auth system
const token = await getAuthToken(); // Your auth logic

// 2. Connect to WebSocket with token
const ws = new WebSocket(`ws://localhost:8080/ws?token=${token}`);

// 3. Handle connection events
ws.onopen = () => {
  console.log('Connected with JWT authentication');
  
  // Send your events
  ws.send(JSON.stringify({
    permalink: "blahblahblah",
    user_id: "user123"
  }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log('Received:', data);
};

ws.onerror = (error) => {
  console.error('WebSocket error:', error);
};

ws.onclose = (event) => {
  console.log('WebSocket closed:', event.code, event.reason);
};
```

### React Hook Example

```javascript
import { useEffect, useRef, useState } from 'react';

function useWebSocket(token) {
  const ws = useRef(null);
  const [isConnected, setIsConnected] = useState(false);
  const [messages, setMessages] = useState([]);

  useEffect(() => {
    if (!token) return;

    ws.current = new WebSocket(`ws://localhost:8080/ws?token=${token}`);

    ws.current.onopen = () => {
      setIsConnected(true);
      console.log('Connected with JWT');
    };

    ws.current.onmessage = (event) => {
      const data = JSON.parse(event.data);
      setMessages(prev => [...prev, data]);
    };

    ws.current.onclose = () => {
      setIsConnected(false);
    };

    return () => {
      if (ws.current) {
        ws.current.close();
      }
    };
  }, [token]);

  const sendMessage = (message) => {
    if (ws.current && isConnected) {
      ws.current.send(JSON.stringify(message));
    }
  };

  return { isConnected, messages, sendMessage };
}
```

## Security Features

### 1. Token Validation
- ✅ **Signature Verification**: Validates HMAC-SHA256 signature
- ✅ **Expiration Check**: Rejects expired tokens
- ✅ **Issued At Check**: Validates token age
- ✅ **Method Validation**: Only accepts HMAC signing methods

### 2. Error Handling
```go
// Missing token
if tokenStr == "" {
    http.Error(w, "missing JWT", http.StatusUnauthorized)
    return
}

// Invalid token
if err != nil {
    http.Error(w, "invalid JWT", http.StatusUnauthorized)
    log.Printf("websocket auth failed: %v", err)
    return
}
```

### 3. User Tracking
```go
// User code is attached to each connection
client := &Client{
    userCode: userCode,  // <- Tracked for logging/analytics
    // ...
}
```

## Testing

### Generate Test Token

```bash
# Using jwt-cli
jwt sign --secret devsecret '{"user_code":"testuser","exp":1703123456}'

# Test with wscat
wscat -H "Authorization: Bearer YOUR_TOKEN" -c ws://localhost:8080/ws
```

### Test Different Scenarios

```bash
# Valid token
wscat -H "Authorization: Bearer valid-token" -c ws://localhost:8080/ws

# Invalid token
wscat -H "Authorization: Bearer invalid-token" -c ws://localhost:8080/ws

# Missing token
wscat -c ws://localhost:8080/ws
```

## Troubleshooting

### Common Issues

1. **"missing JWT"**
   - Token not provided in header or query param
   - Check token format and submission method

2. **"invalid JWT"**
   - Token signature is invalid
   - Token is expired
   - Wrong JWT_SECRET configured

3. **"jwt secret not configured"**
   - JWT_SECRET environment variable not set
   - Set JWT_SECRET in your environment

### Debug Mode

```bash
# Enable debug logging
export DEBUG_JWT=1

# Check JWT secret is set
echo $JWT_SECRET
```

## Best Practices

1. **Secure Secrets**: Use strong, random secrets in production
2. **Token Expiration**: Set reasonable expiration times (1-24 hours)
3. **HTTPS/WSS**: Use secure connections in production
4. **Token Refresh**: Implement token refresh for long-lived connections
5. **User Tracking**: Use user_code for analytics and debugging 