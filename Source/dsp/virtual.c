// Thunder headphone spatial stage. Independent of the multiband processor.
// Shadow the opposite ear, then add two filtered, symmetric early reflections.
#include "thunder.h"
#include <stdlib.h>
#include <math.h>
#include <string.h>
#if defined(__SSE__) || defined(_M_X64) || defined(__x86_64__)
#include <xmmintrin.h>
#define VIRTUAL_HAS_SSE 1
static inline unsigned int v_ftz_enter(void){
 unsigned int old=_mm_getcsr();
 _mm_setcsr(old|0x8040u); // FTZ | DAZ
 return old;
}
static inline void v_ftz_exit(unsigned int old){ _mm_setcsr(old); }
#else
#define VIRTUAL_HAS_SSE 0
static inline unsigned int v_ftz_enter(void){ return 0; }
static inline void v_ftz_exit(unsigned int old){ (void)old; }
#endif
#define N 8192
#define MASK (N-1)
struct Thunder {
 int at,ear,r1,r2,r3,r4;
 float gain,release;
 float l[N],r[N],wall[N],shadowL,shadowR,side,air,low,room;
};
void thunder_reset(Thunder*s,int rate){
 if(!s)return;
 memset(s,0,sizeof *s);
 if(rate<8000||rate>384000)rate=48000;
 s->gain=1; s->release=-expm1f(-1.f/(.085f*rate));
 s->ear=(int)(rate*.00033+.5);
 s->r1=(int)(rate*.0051+.5);
 s->r2=(int)(rate*.0087+.5);
 s->r3=(int)(rate*.0132+.5);
 s->r4=(int)(rate*.0176+.5);
 s->low=1-expf(-6.2831853f*1150/rate);
 s->air=1-expf(-6.2831853f*210/rate);
 s->room=1-expf(-6.2831853f*5400/rate);
}
Thunder* thunder_create(int rate,ThunderMode mode){
 (void)mode;
 Thunder*s=calloc(1,sizeof *s);thunder_reset(s,rate);return s;
}
int thunder_latency(const Thunder*s){(void)s;return 0;}
void thunder_free(Thunder*s){free(s);}
static inline float clean(float x){return x>=-32&&x<=32?x:0;}
// Unity below the knee. Smoothly approach 0.985 without a flat top.
// One envelope for the stereo pair keeps the image centered.
static inline float linked(Thunder*s,float peak){
 float target=1.f;
 if(peak>.90f){
  float over=peak-.90f;
  target=(.90f+.085f*over/(.085f+over))/peak;
 }
 if(target<s->gain)s->gain=target;
 else s->gain+=(target-s->gain)*s->release;
 return s->gain;
}
static inline float filter(float y,float x,float c){
 float v=y+c*(x-y);
#if !VIRTUAL_HAS_SSE
 if(fabsf(v)<1e-22f)return 0;
#endif
 return v;
}
void thunder_process(Thunder*s,const float*l,const float*r,float*a,float*b,int n,int add){
 if(!s||!a||!b)return;
 unsigned int mxcsr=v_ftz_enter();
 for(int i=0;i<n;i++){
  float x=clean(l?l[i]:0),y=clean(r?r[i]:0);
  int k=s->at;
  float side=.5f*(x-y);
  s->side=filter(s->side,side,s->air);
  s->wall[k]=filter(s->wall[(k+MASK)&MASK],side-s->side,s->room);
  s->l[k]=s->shadowL=filter(s->shadowL,x,s->low);
  s->r[k]=s->shadowR=filter(s->shadowR,y,s->low);
  int d=(k+N-s->ear)&MASK;
  // Asymmetric 4-tap micro-room on band-limited side channel.
  // Projecting ITD/shadow crossfeed onto the side channel keeps mono completely
  // flat (eliminates the ~1-1.5 kHz comb notch on centered vocals).
  float crossSide=.5f*((s->r[d]-s->shadowL)-(s->l[d]-s->shadowR));
  float early=.145f*s->wall[(k+N-s->r1)&MASK]
             -.095f*s->wall[(k+N-s->r2)&MASK]
             +.068f*s->wall[(k+N-s->r3)&MASK]
             -.042f*s->wall[(k+N-s->r4)&MASK];
  float spatial=.24f*crossSide+early+.19f*s->wall[k];
  float u=.98f*x+spatial;
  float v=.98f*y-spatial;
  float g=linked(s,fmaxf(fabsf(u),fabsf(v)));
  u*=g;v*=g;
  a[i]=(add?a[i]:0)+u;b[i]=(add?b[i]:0)+v;
  s->at=(k+1)&MASK;
 }
 v_ftz_exit(mxcsr);
}
