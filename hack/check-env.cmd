@echo off
rem Read-only environment check for Windows. It changes nothing.
echo == System ==
powershell -NoProfile -Command "$c = Get-CimInstance Win32_ComputerSystem; $o = Get-CimInstance Win32_OperatingSystem; 'CPU threads : ' + $c.NumberOfLogicalProcessors; 'RAM (GB)    : ' + [math]::Round($c.TotalPhysicalMemory / 1GB); 'Windows     : ' + $o.Caption + ' build ' + $o.BuildNumber; Get-CimInstance Win32_LogicalDisk -Filter 'DriveType=3' | ForEach-Object { $_.DeviceID + ' free (GB) : ' + [math]::Round($_.FreeSpace / 1GB) }"
echo.
echo == GPU ==
where nvidia-smi >nul 2>nul
if errorlevel 1 (echo nvidia-smi not found) else (nvidia-smi -L)
echo.
echo == WSL ==
where wsl >nul 2>nul
if errorlevel 1 (echo WSL not found) else (wsl -l -v)
echo.
echo == Tools ==
for %%t in (git docker claude) do call :tool %%t
echo.
pause
exit /b 0

:tool
where %1 >nul 2>nul
if errorlevel 1 (echo %1: not found) else (echo %1: found)
exit /b 0
