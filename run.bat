@echo off
chcp 65001 > nul
title Ozon Turbo-PVZ KGT Agent
echo =========================================================
echo    OZON TURBO-PVZ KGT AGENT (Xprinter XP-365B)
echo =========================================================
echo.
echo Запуск агента в реальном режиме печати (WinSpool)...
echo Веб-дашборд доступен по адресу: http://localhost:8080
echo.
kgt-agent.exe
pause
