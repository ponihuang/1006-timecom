# 開發環境
- 我們主要用中文溝通，範圍包括「AI 對話框的訊息」、「implementation plan」、「你回應的結果」。
- 可以使用非中文的範圍「程式碼」、「程式專業用語」。
- 系統操作工具，能使用 powershell 、cmd 、golang。沒有 python。

# 專案開發規則
- 這是一個 golang + gin + gorm + mysql 的專案
- 每個功能的編寫，都會由 PM 在 docs/specs/ 下新增一個 .req.md 文件, 並且請 antigravity 生成一個對應的 .design.md 文件。並且依照 .design.md 文件，生成一個對應的 .api.json POSTMAN文件。由人工確認無誤後，再進行程式碼編寫。
- 所有 .req.md 文件，antigravity / copilot / chatgpt / codex 只能讀取，不能修改。
