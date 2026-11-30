
Authenticate user via Steam OpenID and return JWT token in Cookie/URL

Use this route as redirect URL for Steams login.

Sucessfull login with Steam will redirect to `/v1/ping#auth_token=<token>`
Additionally, the token is returned in a Set-Cookie header

The token can be used to authenticate an API requests without the need to apply for a dedicated API key.
Though, individual user tokens are subject to strict rate limits.  

The token is valid to be used as Bearer token or as cookie.

Example Steam Login URL: `https://steamcommunity.com/openid/login?openid.mode=checkid_setup&openid.ns=http://specs.openid.net/auth/2.0&openid.identity=http://specs.openid.net/auth/2.0/identifier_select&openid.claimed_id=http://specs.openid.net/auth/2.0/identifier_select&openid.return_to=https://api.steaminputdb.com/v1/steam/login&openid.realm=https://api.steaminputdb.com`
