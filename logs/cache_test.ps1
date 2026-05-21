$tok = (Invoke-RestMethod -Uri "http://localhost:8080/api/v1/auth/login" -Method POST -Body '{"username":"admin","password":"admin123"}' -ContentType "application/json" -ErrorAction Stop).data.token
$h = @{Authorization="Bearer $tok"}

Write-Output "`n[Stats] MISS -> HIT"
$s1 = Invoke-WebRequest "http://localhost:8080/api/v1/stats" -UseBasicParsing -TimeoutSec 10
$s2 = Invoke-WebRequest "http://localhost:8080/api/v1/stats" -UseBasicParsing -TimeoutSec 10
$m1 = ($s1.Content | ConvertFrom-Json).message
$m2 = ($s2.Content | ConvertFrom-Json).message
$same = $s1.Content -eq $s2.Content
Write-Output "  MISS=$m1  HIT=$m2  same=$same"

Write-Output "`n[List] MISS -> HIT"
$l1 = Invoke-WebRequest "http://localhost:8080/api/admin/v1/articles?page=1&limit=10" -UseBasicParsing -Headers $h -TimeoutSec 10
$l2 = Invoke-WebRequest "http://localhost:8080/api/admin/v1/articles?page=1&limit=10" -UseBasicParsing -Headers $h -TimeoutSec 10
$t1 = ($l1.Content | ConvertFrom-Json).data.total
$t2 = ($l2.Content | ConvertFrom-Json).data.total
$same = $l1.Content -eq $l2.Content
Write-Output "  MISS=$t1  HIT=$t2  same=$same"

Write-Output "`n[Trend] MISS -> HIT"
$tr1 = Invoke-WebRequest "http://localhost:8080/api/admin/v1/stats/trend?days=7" -UseBasicParsing -Headers $h -TimeoutSec 10
$tr2 = Invoke-WebRequest "http://localhost:8080/api/admin/v1/stats/trend?days=7" -UseBasicParsing -Headers $h -TimeoutSec 10
$tm1 = ($tr1.Content | ConvertFrom-Json).message
$tm2 = ($tr2.Content | ConvertFrom-Json).message
$same = $tr1.Content -eq $tr2.Content
Write-Output "  MISS=$tm1  HIT=$tm2  same=$same"

Write-Output "`n[Invalidation] POST -> GET"
$beforeT = $t1
$postR = Invoke-WebRequest "http://localhost:8080/api/admin/v1/articles" -UseBasicParsing -Method POST -Body '{"title":"Inv1","content":"c","category":"tech","status":"published"}' -ContentType "application/json" -Headers $h -TimeoutSec 10
$afterR = Invoke-WebRequest "http://localhost:8080/api/admin/v1/articles?page=1&limit=10" -UseBasicParsing -Headers $h -TimeoutSec 10
$afterT = ($afterR.Content | ConvertFrom-Json).data.total
$dbCount = (Invoke-WebRequest "http://localhost:8080/api/v1/stats" -UseBasicParsing -TimeoutSec 10).Content | ConvertFrom-Json
$dbArt = $dbCount.data.articles
Write-Output "  before=$beforeT  after=$afterT  db=$dbArt"
if($afterT -gt $beforeT) { Write-Output "  PASS: cache invalidated + new article visible" }
else { Write-Output "  FAIL: count=$afterT (expected>$beforeT, must >)" }

$lastId = ($afterR.Content | ConvertFrom-Json).data.list | Select-Object -Last 1 | Select-Object -ExpandProperty id
Invoke-WebRequest "http://localhost:8080/api/admin/v1/articles/$lastId" -Method DELETE -UseBasicParsing -Headers $h -TimeoutSec 10 | Out-Null
Write-Output "  cleaned id=$lastId"
