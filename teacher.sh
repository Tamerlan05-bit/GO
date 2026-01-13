KEY_INTERVIEW=$ ( grep -oP 'SEE INTERVIEW #\K[0-9]+' streets/Buckingham_Place) 
echo "$KEY_INTERVIEW" 
cat "interviews/interview-$KEY_INTERVIEW" 
echo "$MAIN_SUPSECT"