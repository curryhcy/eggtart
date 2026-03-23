# Append First-Line Feedback
# Usage: Change $TICKET_ID to actual ticket ID, then run .\append_feedback.ps1

$BASE_URL = "http://eggtart.tianjinzhaofa.cn/api/v1"
$TOKEN = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjo4LCJ1c2VybmFtZSI6Ind1amkiLCJpc3MiOiJsaWdodGhvdXNlLWJhY2tlbmQiLCJleHAiOjE3NzQwODY1MDQsImlhdCI6MTc3NDAwMDEwNH0.EGKuM-M5UrUieAAFTuDPCthWB3sholw1VPtMbk7NX64"

# Set the ticket ID to append feedback (MUST CHANGE)
$TICKET_ID = 1

# Set TLS 1.2
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

Write-Host "Appending first-line feedback to ticket $TICKET_ID ..." -ForegroundColor Green

$body = @{
    ticketId = $TICKET_ID
    callTime = "2026-03-20 14:30:00"
    callPhone = "13800138001"
    upgradeReason = "Customer called again to urge, emotionally agitated"
    categoryId1 = 1
    categoryId2 = 102
    relatedPolicy = "POL202603200001"
    serviceRecord = "Customer inquired about claim progress again, emotions soothed and promised response today"
    seatName = "Xiao Wang"
    seatId = "SEAT002"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Method POST -Uri "$BASE_URL/ticket/appendFeedback" `
        -Headers @{ "Authorization" = "Bearer $TOKEN"; "Content-Type" = "application/json" } `
        -Body $body
    
    Write-Host "Append success!" -ForegroundColor Green
    $response | ConvertTo-Json -Depth 10
} catch {
    Write-Host "Append failed: $_" -ForegroundColor Red
}
