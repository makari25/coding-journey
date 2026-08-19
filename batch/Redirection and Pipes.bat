:: Redirect output to a file (overwrite)
echo Hello > output.txt

:: Append to file
echo World >> output.txt

:: Redirect input
sort < input.txt

:: Pipe output of one command to another
dir | find "txt"

:: Redirect errors
command 2> error.log
command > all.log 2>&1