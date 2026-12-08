# HelloAPI promotion test results

Run: 2026-12-08 15:44:02 IST

| Env | Case | Expected | Actual | Result |
|---|---|---|---|---|
| dev | PRODUCTION token: GET /greet routed to http://localhost:8080 | `200 *"backend":"dev-production"*Hello, dev*` | `200 {"backend":"dev-production","message":"Hello, dev"}` | PASS |
| dev | PRODUCTION token: GET /health | `200 *"status":"UP"*` | `200 {"backend":"dev-production","status":"UP"}` | PASS |
| dev | PRODUCTION token: POST /echo JSON body passthrough | `200 *"received":{"env":"dev","n":1}*` | `200 {"backend":"dev-production","contentType":"application/json","hasAuthHdr":false,"received":{"env":"dev","n":1}}` | PASS |
| dev | PRODUCTION token: GET /status?code=503 passthrough | `503 *"status":503*` | `503 {"backend":"dev-production","status":503}` | PASS |
| dev | PRODUCTION token: GET /greet 3s delay (< 30000ms timeout) | `200 *Hello*` | `200 {"backend":"dev-production","message":"Hello, World"}` | PASS |
| dev | production endpoint XML: no unreplaced ${...} | `0` | `0` | PASS |
| dev | production endpoint XML: url + timeout from properties | `uri-template="http://localhost:8080" <duration>30000</duration>` | `uri-template="http://localhost:8080" <duration>30000</duration>` | PASS |
| dev | PRODUCTION token: 50000ms backend vs 30000ms timeout (gave up after 41s) | `500 *101504*Send timeout*` | `500 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>101504</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>Send timeout</am:description></am:fault>` | PASS |
| dev | SANDBOX token: GET /greet routed to http://localhost:8090 | `200 *"backend":"dev-sandbox"*Hello, dev*` | `200 {"backend":"dev-sandbox","message":"Hello, dev"}` | PASS |
| dev | SANDBOX token: GET /health | `200 *"status":"UP"*` | `200 {"backend":"dev-sandbox","status":"UP"}` | PASS |
| dev | SANDBOX token: POST /echo JSON body passthrough | `200 *"received":{"env":"dev","n":1}*` | `200 {"backend":"dev-sandbox","contentType":"application/json","hasAuthHdr":false,"received":{"env":"dev","n":1}}` | PASS |
| dev | SANDBOX token: GET /status?code=503 passthrough | `503 *"status":503*` | `503 {"backend":"dev-sandbox","status":503}` | PASS |
| dev | SANDBOX token: GET /greet 3s delay (< 20000ms timeout) | `200 *Hello*` | `200 {"backend":"dev-sandbox","message":"Hello, World"}` | PASS |
| dev | sandbox endpoint XML: no unreplaced ${...} | `0` | `0` | PASS |
| dev | sandbox endpoint XML: url + timeout from properties | `uri-template="http://localhost:8090" <duration>20000</duration>` | `uri-template="http://localhost:8090" <duration>20000</duration>` | PASS |
| dev | SANDBOX token: 40000ms backend vs 20000ms timeout (gave up after 26s) | `500 *101504*Send timeout*` | `500 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>101504</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>Send timeout</am:description></am:fault>` | PASS |
| dev | GET /greet without token | `401 *900902*` | `401 <ams:fault xmlns:ams="http://wso2.org/apimanager/security"><ams:code>900902</ams:code><ams:message>Missing Credentials</ams:message><ams:description>Invalid Credentials. Make sure your API invocation call has a header: 'null : Bearer ACCESS_TOKEN' or 'null : Basic ACCESS_TOKEN' or 'apikey: API_KEY'</ams:description></ams:fault>` | PASS |
| dev | GET /greet invalid token | `401 *900901*` | `401 <ams:fault xmlns:ams="http://wso2.org/apimanager/security"><ams:code>900901</ams:code><ams:message>Invalid Credentials</ams:message><ams:description>Access failure for API: /hello/1.0.0, version: 1.0.0 status: (900901) - Invalid Credentials. Make sure you have provided the correct security credentials</ams:description></ams:fault>` | PASS |
| dev | GET /notdefined (no such resource) | `404 *No matching resource*` | `404 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>404</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>No matching resource found for given API Request</am:description></am:fault>` | PASS |
| test | PRODUCTION token: GET /greet routed to http://localhost:8081 | `200 *"backend":"test-production"*Hello, test*` | `200 {"backend":"test-production","message":"Hello, test"}` | PASS |
| test | PRODUCTION token: GET /health | `200 *"status":"UP"*` | `200 {"backend":"test-production","status":"UP"}` | PASS |
| test | PRODUCTION token: POST /echo JSON body passthrough | `200 *"received":{"env":"test","n":1}*` | `200 {"backend":"test-production","contentType":"application/json","hasAuthHdr":false,"received":{"env":"test","n":1}}` | PASS |
| test | PRODUCTION token: GET /status?code=503 passthrough | `503 *"status":503*` | `503 {"backend":"test-production","status":503}` | PASS |
| test | PRODUCTION token: GET /greet 3s delay (< 60000ms timeout) | `200 *Hello*` | `200 {"backend":"test-production","message":"Hello, World"}` | PASS |
| test | production endpoint XML: no unreplaced ${...} | `0` | `0` | PASS |
| test | production endpoint XML: url + timeout from properties | `uri-template="http://localhost:8081" <duration>60000</duration>` | `uri-template="http://localhost:8081" <duration>60000</duration>` | PASS |
| test | PRODUCTION token: 80000ms backend vs 60000ms timeout (gave up after 67s) | `500 *101504*Send timeout*` | `500 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>101504</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>Send timeout</am:description></am:fault>` | PASS |
| test | SANDBOX token: GET /greet routed to http://localhost:8091 | `200 *"backend":"test-sandbox"*Hello, test*` | `200 {"backend":"test-sandbox","message":"Hello, test"}` | PASS |
| test | SANDBOX token: GET /health | `200 *"status":"UP"*` | `200 {"backend":"test-sandbox","status":"UP"}` | PASS |
| test | SANDBOX token: POST /echo JSON body passthrough | `200 *"received":{"env":"test","n":1}*` | `200 {"backend":"test-sandbox","contentType":"application/json","hasAuthHdr":false,"received":{"env":"test","n":1}}` | PASS |
| test | SANDBOX token: GET /status?code=503 passthrough | `503 *"status":503*` | `503 {"backend":"test-sandbox","status":503}` | PASS |
| test | SANDBOX token: GET /greet 3s delay (< 45000ms timeout) | `200 *Hello*` | `200 {"backend":"test-sandbox","message":"Hello, World"}` | PASS |
| test | sandbox endpoint XML: no unreplaced ${...} | `0` | `0` | PASS |
| test | sandbox endpoint XML: url + timeout from properties | `uri-template="http://localhost:8091" <duration>45000</duration>` | `uri-template="http://localhost:8091" <duration>45000</duration>` | PASS |
| test | SANDBOX token: 65000ms backend vs 45000ms timeout (gave up after 56s) | `500 *101504*Send timeout*` | `500 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>101504</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>Send timeout</am:description></am:fault>` | PASS |
| test | GET /greet without token | `401 *900902*` | `401 <ams:fault xmlns:ams="http://wso2.org/apimanager/security"><ams:code>900902</ams:code><ams:message>Missing Credentials</ams:message><ams:description>Invalid Credentials. Make sure your API invocation call has a header: 'null : Bearer ACCESS_TOKEN' or 'null : Basic ACCESS_TOKEN' or 'apikey: API_KEY'</ams:description></ams:fault>` | PASS |
| test | GET /greet invalid token | `401 *900901*` | `401 <ams:fault xmlns:ams="http://wso2.org/apimanager/security"><ams:code>900901</ams:code><ams:message>Invalid Credentials</ams:message><ams:description>Access failure for API: /hello/1.0.0, version: 1.0.0 status: (900901) - Invalid Credentials. Make sure you have provided the correct security credentials</ams:description></ams:fault>` | PASS |
| test | GET /notdefined (no such resource) | `404 *No matching resource*` | `404 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>404</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>No matching resource found for given API Request</am:description></am:fault>` | PASS |
| qa | PRODUCTION token: GET /greet routed to http://localhost:8082 | `200 *"backend":"qa-production"*Hello, qa*` | `200 {"backend":"qa-production","message":"Hello, qa"}` | PASS |
| qa | PRODUCTION token: GET /health | `200 *"status":"UP"*` | `200 {"backend":"qa-production","status":"UP"}` | PASS |
| qa | PRODUCTION token: POST /echo JSON body passthrough | `200 *"received":{"env":"qa","n":1}*` | `200 {"backend":"qa-production","contentType":"application/json","hasAuthHdr":false,"received":{"env":"qa","n":1}}` | PASS |
| qa | PRODUCTION token: GET /status?code=503 passthrough | `503 *"status":503*` | `503 {"backend":"qa-production","status":503}` | PASS |
| qa | PRODUCTION token: GET /greet 3s delay (< 90000ms timeout) | `200 *Hello*` | `200 {"backend":"qa-production","message":"Hello, World"}` | PASS |
| qa | production endpoint XML: no unreplaced ${...} | `0` | `0` | PASS |
| qa | production endpoint XML: url + timeout from properties | `uri-template="http://localhost:8082" <duration>90000</duration>` | `uri-template="http://localhost:8082" <duration>90000</duration>` | PASS |
| qa | PRODUCTION token: 110000ms backend vs 90000ms timeout (gave up after 97s) | `500 *101504*Send timeout*` | `500 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>101504</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>Send timeout</am:description></am:fault>` | PASS |
| qa | SANDBOX token: GET /greet routed to http://localhost:8092 | `200 *"backend":"qa-sandbox"*Hello, qa*` | `200 {"backend":"qa-sandbox","message":"Hello, qa"}` | PASS |
| qa | SANDBOX token: GET /health | `200 *"status":"UP"*` | `200 {"backend":"qa-sandbox","status":"UP"}` | PASS |
| qa | SANDBOX token: POST /echo JSON body passthrough | `200 *"received":{"env":"qa","n":1}*` | `200 {"backend":"qa-sandbox","contentType":"application/json","hasAuthHdr":false,"received":{"env":"qa","n":1}}` | PASS |
| qa | SANDBOX token: GET /status?code=503 passthrough | `503 *"status":503*` | `503 {"backend":"qa-sandbox","status":503}` | PASS |
| qa | SANDBOX token: GET /greet 3s delay (< 60000ms timeout) | `200 *Hello*` | `200 {"backend":"qa-sandbox","message":"Hello, World"}` | PASS |
| qa | sandbox endpoint XML: no unreplaced ${...} | `0` | `0` | PASS |
| qa | sandbox endpoint XML: url + timeout from properties | `uri-template="http://localhost:8092" <duration>60000</duration>` | `uri-template="http://localhost:8092" <duration>60000</duration>` | PASS |
| qa | SANDBOX token: 80000ms backend vs 60000ms timeout (gave up after 71s) | `500 *101504*Send timeout*` | `500 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>101504</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>Send timeout</am:description></am:fault>` | PASS |
| qa | GET /greet without token | `401 *900902*` | `401 <ams:fault xmlns:ams="http://wso2.org/apimanager/security"><ams:code>900902</ams:code><ams:message>Missing Credentials</ams:message><ams:description>Invalid Credentials. Make sure your API invocation call has a header: 'null : Bearer ACCESS_TOKEN' or 'null : Basic ACCESS_TOKEN' or 'apikey: API_KEY'</ams:description></ams:fault>` | PASS |
| qa | GET /greet invalid token | `401 *900901*` | `401 <ams:fault xmlns:ams="http://wso2.org/apimanager/security"><ams:code>900901</ams:code><ams:message>Invalid Credentials</ams:message><ams:description>Access failure for API: /hello/1.0.0, version: 1.0.0 status: (900901) - Invalid Credentials. Make sure you have provided the correct security credentials</ams:description></ams:fault>` | PASS |
| qa | GET /notdefined (no such resource) | `404 *No matching resource*` | `404 <am:fault xmlns:am="http://wso2.org/apimanager"><am:code>404</am:code><am:type>Status report</am:type><am:message>Runtime Error</am:message><am:description>No matching resource found for given API Request</am:description></am:fault>` | PASS |

**57 passed, 0 failed**
