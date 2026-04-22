local jwt = require("resty.jwt")

if ngx.var.request_method == "OPTIONS" then
    return
end

local auth_header = ngx.var.http_Authorization
if not auth_header then
    ngx.log(ngx.ERR, "Auth error: Missing Authorization header")
    ngx.header["Access-Control-Allow-Origin"] = "*"
    ngx.status = ngx.HTTP_UNAUTHORIZED
    ngx.exit(ngx.HTTP_UNAUTHORIZED)
end

local _, _, token = string.find(auth_header, "Bearer%s+(.+)")
if not token then
    ngx.log(ngx.WARN, "Auth error: Invalid header format")
    ngx.header["Access-Control-Allow-Origin"] = "*"
    ngx.status = ngx.HTTP_BAD_REQUEST
    ngx.exit(ngx.HTTP_BAD_REQUEST)
end

local jwt_secrets = ngx.shared.jwt_secrets
local secret = jwt_secrets:get("secret_key")

local jwt_obj = jwt:verify(secret, token)
if not jwt_obj.verified then
    ngx.log(ngx.ERR, "JWT verification failed: ", jwt_obj.reason)
    ngx.header["Access-Control-Allow-Origin"] = "*"
    ngx.status = ngx.HTTP_UNAUTHORIZED
    ngx.exit(ngx.HTTP_UNAUTHORIZED)
end

ngx.var.jwt_user_id = jwt_obj.payload.user_id or ""
ngx.log(ngx.INFO, "JWT authenticated for user: " .. (jwt_obj.payload.user_id or "unknown"))
