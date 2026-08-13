#!/bin/bash
# 飞书消息自动输入到 VS Code 终端
# 用法: ./feishu-to-terminal.sh

LOG_FILE="$HOME/.lark-channel/profiles/claude/logs/bridge-*.jsonl"

echo "监听飞书消息中..."
echo "在飞书发消息会自动输入到 VS Code 终端"
echo "按 Ctrl+C 退出"

# 监听日志文件
tail -f $LOG_FILE | while read line; do
    # 解析消息内容
    if echo "$line" | grep -q '"phase":"intake".*"event":"enter"'; then
        # 提取消息内容
        preview=$(echo "$line" | grep -o '"preview":"[^"]*"' | cut -d'"' -f4)
        if [ -n "$preview" ]; then
            echo "收到消息: $preview"
            # 使用 VS Code 命令插入到终端
            code --command "workbench.action.terminal.sendSequence" --args "{\"text\": \"$preview\\n\"}"
        fi
    fi
done
