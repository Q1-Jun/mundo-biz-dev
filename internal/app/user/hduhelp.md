明白了，以下是针对 **HDUHelp 登录接口** 的 RESTful API 文档整理，适用于三方接入开发：

------

## **HDUHelp RESTful API 接口文档**

### **1. 接口概述**

HDUHelp 登录接口基于 OAuth2 授权流程，支持：

1. 获取用户授权的跳转链接。
2. 使用授权码换取访问令牌。
3. 使用访问令牌获取用户信息。

------

### **2. API 详细说明**

#### **2.1 获取用户授权链接**

- **接口描述：** 获取用户授权登录的跳转链接。

- **请求方法：** `GET`

- **请求 URL：**

  ```
  https://api.hduhelp.com/oauth/authorize
  ```

- **请求参数：**

  | 参数名        | 类型   | 必填 | 描述                       |
  | ------------- | ------ | ---- | -------------------------- |
  | response_type | string | 是   | 固定值：`code`             |
  | client_id     | string | 是   | 分配给应用的 `ClientID`    |
  | redirect_uri  | string | 是   | 授权成功后的回调地址       |
  | state         | string | 是   | 防止 CSRF 攻击的随机字符串 |

- **请求示例：**

  ```
  GET https://api.hduhelp.com/oauth/authorize?response_type=code&client_id=YOUR_CLIENT_ID&redirect_uri=YOUR_REDIRECT_URI&state=RANDOM_STATE
  ```

- **响应：** 用户被重定向到登录页面。

------

#### **2.2 获取访问令牌**

- **接口描述：** 通过授权码换取访问令牌。

- **请求方法：** `POST`

- **请求 URL：**

  ```
  https://api.hduhelp.com/oauth/token
  ```

- **请求参数（Query）：**

  | 参数名        | 类型   | 必填 | 描述                              |
  | ------------- | ------ | ---- | --------------------------------- |
  | client_id     | string | 是   | 分配给应用的 `ClientID`           |
  | client_secret | string | 是   | 分配给应用的 `ClientSecret`       |
  | grant_type    | string | 是   | 固定值：`authorization_code`      |
  | code          | string | 是   | 授权流程返回的 `code` 参数        |
  | state         | string | 是   | 初始授权请求时传入的 `state` 参数 |

- **请求示例：**

  ```
  POST https://api.hduhelp.com/oauth/token?client_id=YOUR_CLIENT_ID&client_secret=YOUR_CLIENT_SECRET&grant_type=authorization_code&code=AUTH_CODE&state=RANDOM_STATE
  ```

- **响应：**

  - 成功：

    ```json
    {
      "error": 0,
      "msg": "success",
      "data": {
        "access_token": "ACCESS_TOKEN",
        "access_token_expire": 7200,
        "refresh_token": "REFRESH_TOKEN",
        "refresh_token_expire": 2592000,
        "staff_id": "12345",
        "staff_name": "John Doe",
        "staff_type": "staff",
        "user_id": "67890"
      }
    }
    ```

  - 失败：

    ```json
    {
      "error": 1,
      "msg": "Invalid code"
    }
    ```

------

#### **2.3 获取用户信息**

- **接口描述：** 使用访问令牌获取用户的详细信息。

- **请求方法：** `GET`

- **请求 URL：**

  ```
  https://api.hduhelp.com/salmon_base/person/info
  ```

- **请求头：**

  | 参数名        | 类型   | 必填 | 描述                       |
  | ------------- | ------ | ---- | -------------------------- |
  | Authorization | string | 是   | 格式：`token ACCESS_TOKEN` |

- **请求示例：**

  ```
  GET https://api.hduhelp.com/salmon_base/person/info
  Authorization: token ACCESS_TOKEN
  ```

- **响应：**

  - 成功：

    ```json
    {
      "error": 0,
      "msg": "success",
      "data": {
        "staffId": "12345",
        "staffName": "John Doe",
        "staffState": "active",
        "staffType": "staff",
        "unitCode": "COMPANY_CODE"
      }
    }
    ```

  - 失败：

    ```json
    {
      "error": 1,
      "msg": "Invalid token"
    }
    ```

------

### **3. 接入流程**

1. **生成授权链接**
   - 调用 **2.1 获取用户授权链接** 接口，生成用户登录跳转 URL。
2. **用户授权登录**
   - 用户访问授权链接并完成授权，回调地址会收到 `code` 和 `state` 参数。
3. **获取访问令牌**
   - 使用回调返回的 `code` 调用 **2.2 获取访问令牌** 接口，获取 `access_token`。
4. **获取用户信息**
   - 使用获取的 `access_token` 调用 **2.3 获取用户信息** 接口，获取用户详细信息。

------

### **4. 错误码说明**

| 错误码 | 描述                 | 解决方法                                |
| ------ | -------------------- | --------------------------------------- |
| 0      | 成功                 | -                                       |
| 1      | 参数错误或无效授权码 | 检查 `code`、`state` 和请求参数是否正确 |
| 2      | 令牌过期或无效       | 重新请求 `access_token`                 |

------

### **5. 示例请求流程**

1. **引导用户授权：**

   ```bash
   GET https://api.hduhelp.com/oauth/authorize?response_type=code&client_id=123&redirect_uri=https://your-callback.com&state=xyz
   ```

2. **获取访问令牌：**

   ```bash
   POST https://api.hduhelp.com/oauth/token?client_id=123&client_secret=abc&grant_type=authorization_code&code=abc123&state=xyz
   ```

3. **获取用户信息：**

   ```bash
   GET https://api.hduhelp.com/salmon_base/person/info
   Authorization: token ACCESS_TOKEN
   ```

通过以上 RESTful API 文档，三方可以轻松集成 HDUHelp 登录功能。