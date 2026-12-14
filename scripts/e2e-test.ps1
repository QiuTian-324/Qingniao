# 端到端验证：注册 → 搜索 → 申请 → 同意 → 好友列表
$ErrorActionPreference = "Stop"
$base = "http://127.0.0.1:8080/api/v1"

function Post-Json($url, $obj, $token) {
    $json = $obj | ConvertTo-Json -Depth 6 -Compress
    $bytes = [System.Text.Encoding]::UTF8.GetBytes($json)
    $headers = @{}
    if ($token) { $headers["Authorization"] = "Bearer $token" }
    try {
        return Invoke-RestMethod -Uri $url -Method Post -Body $bytes -ContentType "application/json; charset=utf-8" -Headers $headers
    } catch {
        $body = $_.ErrorDetails.Message
        if (-not $body) { throw }
        return ($body | ConvertFrom-Json)
    }
}

function Get-Json($url, $token) {
    $headers = @{}
    if ($token) { $headers["Authorization"] = "Bearer $token" }
    try {
        return Invoke-RestMethod -Uri $url -Method Get -Headers $headers
    } catch {
        $body = $_.ErrorDetails.Message
        if (-not $body) { throw }
        return ($body | ConvertFrom-Json)
    }
}

Write-Output "1) 注册两个账号"
$regA = Post-Json "$base/auth/register" @{ username = "zhangsan"; nickname = "张三"; password = "Abc123456"; confirmPassword = "Abc123456"; email = "zhangsan@corp.com" }
$regB = Post-Json "$base/auth/register" @{ username = "lisi"; nickname = "李四"; password = "Abc123456"; confirmPassword = "Abc123456" }
if ($regA.code -ne 0) {
    Write-Output ("  张三已存在，改为登录：" + $regA.message)
    $regA = Post-Json "$base/auth/login" @{ account = "zhangsan"; password = "Abc123456" }
}
if ($regB.code -ne 0) {
    Write-Output ("  李四已存在，改为登录：" + $regB.message)
    $regB = Post-Json "$base/auth/login" @{ account = "lisi"; password = "Abc123456" }
}
$tokenA = $regA.data.accessToken
$tokenB = $regB.data.accessToken
$uidA = $regA.data.user.uid
Write-Output ("  张三 uid=" + $uidA + "  李四 uid=" + $regB.data.user.uid)

Write-Output "2) 李四搜索张三"
$search = Get-Json "$base/users/search?keyword=$uidA" $tokenB
Write-Output ("  命中 " + $search.data.list.Count + " 人，relation=" + $search.data.list[0].relation)

Write-Output "3) 李四向张三发起好友申请"
$apply = Post-Json "$base/friend-requests" @{ toUid = $uidA; message = "我是产品部李四"; remark = "李四-产品" } $tokenB
Write-Output ("  code=" + $apply.code + " requestId=" + $apply.data.requestId)

Write-Output "4) 张三查看未读与申请列表"
$unread = Get-Json "$base/friend-requests/unread" $tokenA
$list = Get-Json "$base/friend-requests?type=received" $tokenA
Write-Output ("  未读=" + $unread.data.pendingReceived + " 列表条数=" + $list.data.total + " 申请人=" + $list.data.list[0].user.nickname)
$reqId = $list.data.list[0].id

Write-Output "5) 张三同意申请（附带备注）"
$accept = Post-Json "$base/friend-requests/$reqId/accept" @{ remark = "四哥"; groupName = "同事" } $tokenA
Write-Output ("  code=" + $accept.code + " 好友=" + $accept.data.friend.nickname + " 备注=" + $accept.data.friend.remark)

Write-Output "6) 双方好友列表"
$friendsA = Get-Json "$base/friends" $tokenA
$friendsB = Get-Json "$base/friends" $tokenB
Write-Output ("  张三好友数=" + $friendsA.data.total + " 分组=" + ($friendsA.data.groups.name -join '/'))
Write-Output ("  李四好友数=" + $friendsB.data.total)

Write-Output "7) 重复申请与添加自己（应被拦截）"
$dup = Post-Json "$base/friend-requests" @{ toUid = $uidA } $tokenB
$self = Post-Json "$base/friend-requests" @{ toUid = $uidA } $tokenA
Write-Output ("  重复申请 code=" + $dup.code + " " + $dup.message)
Write-Output ("  加自己 code=" + $self.code + " " + $self.message)

Write-Output "8) 修改备注 + 删除好友"
$upd = Invoke-RestMethod -Uri "$base/friends/$($regB.data.user.uid)" -Method Put -Headers @{ Authorization = "Bearer $tokenA" } -Body ([System.Text.Encoding]::UTF8.GetBytes((@{ remark = "李四同学"; isStar = $true } | ConvertTo-Json))) -ContentType "application/json"
Write-Output ("  改备注 code=" + $upd.code)
$del = Invoke-RestMethod -Uri "$base/friends/$($regB.data.user.uid)" -Method Delete -Headers @{ Authorization = "Bearer $tokenA" }
Write-Output ("  删除好友 code=" + $del.code)
$after = Get-Json "$base/friends" $tokenA
Write-Output ("  删除后好友数=" + $after.data.total)
