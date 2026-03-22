# 类图（精简）

当前项目采用模块化单体，主链路为：`Handler -> Application Service -> Repository -> PostgreSQL`，核心领域对象集中在 `domain`。

```mermaid
classDiagram

class User {
  +int64 ID
  +string Email
  +string Nickname
  +string Bio
  +Role Role
  +UpdateProfile()
  +IsAdmin()
}

class Listing {
  +int64 ID
  +int64 SellerID
  +string Title
  +int64 PriceCents
  +Status Status
  +Update()
  +SubmitForReview()
  +Approve()
  +Reject()
  +Reserve()
  +Archive()
  +MarkSold()
}

class Order {
  +int64 ID
  +int64 ListingID
  +int64 BuyerID
  +int64 SellerID
  +Status Status
  +Cancel()
  +Pay()
  +Ship()
  +Receive()
  +OpenDispute()
  +ResolveForBuyerWin()
  +ResolveForSellerWin()
}

class Dispute {
  +int64 ID
  +int64 OrderID
  +int64 BuyerID
  +int64 SellerID
  +Status Status
  +AddMessage()
  +Resolve()
}

class Message {
  +int64 ID
  +int64 DisputeID
  +int64 SenderID
  +string Content
}

class AuthService
class UserService
class ListingService
class OrderService
class DisputeService
class AdminService

class UserRepository
class ListingRepository
class OrderRepository
class DisputeRepository
class CategoryRepository

class AuthHandler
class UserHandler
class ListingHandler
class OrderHandler
class DisputeHandler
class AdminHandler

class TokenManager
class Router

AuthHandler --> AuthService
UserHandler --> UserService
ListingHandler --> ListingService
OrderHandler --> OrderService
DisputeHandler --> DisputeService
AdminHandler --> AdminService
AdminHandler --> DisputeService

AuthService --> UserRepository
AuthService --> TokenManager
UserService --> UserRepository
ListingService --> ListingRepository
OrderService --> OrderRepository
DisputeService --> DisputeRepository
AdminService --> UserRepository
AdminService --> ListingRepository

UserRepository --> User
ListingRepository --> Listing
OrderRepository --> Order
DisputeRepository --> Dispute
Dispute --> Message
Order --> Listing
Listing --> User
Dispute --> Order
Dispute --> User

Router --> AuthHandler
Router --> UserHandler
Router --> ListingHandler
Router --> OrderHandler
Router --> DisputeHandler
Router --> AdminHandler
```

## 说明

- `User`：用户与管理员统一建模，靠 `Role` 区分权限。
- `Listing`：商品发布先进入 `pending_review`，由管理员审核后才能 `published`。
- `Order`：负责交易状态流转，并在收货完成后允许进入争议流程。
- `Dispute` / `Message`：争议单与争议消息流，支持买卖双方持续追加内容，管理员最终裁决。
- `*Service`：应用层编排用例，不直接暴露数据库细节。
- `*Repository`：PostgreSQL 适配层，实现持久化。
- `*Handler`：HTTP 入口层，负责请求解析、鉴权和响应封装。
