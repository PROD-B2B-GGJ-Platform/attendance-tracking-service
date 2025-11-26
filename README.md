# Attendance Tracking Service

High-throughput attendance recording service capable of handling 10,000+ check-ins/second.

## Version
10.0.0.1

## Technology Stack
- Go 1.21
- PostgreSQL
- Redis
- Batch processing

## Features

### Implemented (MVP)
- ✅ High-concurrency check-in/checkout (buffered writes)
- ✅ Batch processing (1000 events/batch)
- ✅ Geolocation validation
- ✅ Employee attendance history
- ✅ Attendance reports

### Not Implemented
- ❌ Redis caching integration
- ❌ PostgreSQL bulk insert
- ❌ Biometric integration
- ❌ Geofencing validation
- ❌ Real-time dashboard updates
- ❌ Leave integration

## API Endpoints

### Check In
```http
POST /api/v1/attendance/checkin
{
  "employeeId": "EMP001",
  "location": {
    "latitude": 37.7749,
    "longitude": -122.4194
  },
  "deviceId": "DEVICE123"
}
```

### Check Out
```http
POST /api/v1/attendance/checkout
```

### Get Employee Attendance
```http
GET /api/v1/attendance/employee/{id}?from=2024-01-01T00:00:00Z&to=2024-01-31T23:59:59Z
```

### Get Attendance Report
```http
GET /api/v1/attendance/report?from=2024-01-01T00:00:00Z&to=2024-01-31T23:59:59Z
```

## Performance
- Target: 10,000 check-ins/second
- Latency: <50ms for check-in
- Buffer size: 10,000 events
- Batch size: 1,000 events

## Port
8105

## License
Proprietary - GoGrabJob B2B Platform

