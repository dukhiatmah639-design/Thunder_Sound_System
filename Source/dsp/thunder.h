#ifndef THUNDER_H
#define THUNDER_H

// Original stereo sample processor. No operating system or plugin dependency.
typedef enum { T_GAME, T_MOVIE, T_MUSIC, T_VOICE, T_AUTO, T_IEM, T_COUNT } ThunderMode;
typedef struct Thunder Thunder;
Thunder *thunder_create(int sample_rate, ThunderMode mode);
void thunder_reset(Thunder *s, int sample_rate);
int thunder_latency(const Thunder *s);
void thunder_free(Thunder *s);
// In-place and separate input/output buffers supported. A null input channel is silence.
void thunder_process(Thunder *s, const float *l, const float *r, float *out_l, float *out_r, int n, int add);
#endif
