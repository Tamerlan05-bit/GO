#!/bin/sh

KEY_INTERVIEW=$( grep -oE 'SEE INTERVIEW #[0-9]+' streets/Buckingham_Place | grep -oE '[0-9]+')
 
echo "$KEY_INTERVIEW" 
cat "interviews/interview-$KEY_INTERVIEW" 
echo "$MAIN_SUPSECT"