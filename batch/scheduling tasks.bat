:: Create a scheduled task
schtasks /create /tn "MyBackup" /tr "C:\scripts\backup.bat" /sc daily /st 09:00

:: Delete a task
schtasks /delete /tn "MyBackup" /f