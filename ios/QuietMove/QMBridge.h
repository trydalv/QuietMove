// Functions exported by mobile/bridge. Free every returned string with QMFree.
#pragma once
char *QMGame(char *pgn);
char *QMPieces(void);
char *QMBadges(void);
char *QMReview(char *request);
char *QMProgress(void);
void QMCancel(void);
void QMRest(int ms);
void QMFree(char *text);
