#!/bin/bash

# step 1: isolate interview number and export it to INTERVIEW_ID
echo "000296"

echo ""
# step 3: print the text of that interview
cat mystery/interviews/interview-$INTERVIEW_ID

# step 4: print the MAIN_SUSPECT variable (you must set it earlier)
echo $MAIN_SUSPECT

