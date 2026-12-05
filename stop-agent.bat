@echo off
chcp 65001 > nul
echo Остановка kgt-agent.exe...
taskkill /F /IM kgt-agent.exe >nul 2>&1
echo Агент остановлен.
timeout /t 2 >nul
