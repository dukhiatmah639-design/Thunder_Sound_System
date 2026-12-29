// Thunder Dynamic 2.2. One instance per stereo stream. All controls run locally.
// The input is the scanned EQ mix. This stage runs last inside the Thunder block.
#include "thunder.h"
#include <math.h>
#include <stdlib.h>
#include <string.h>
#if defined(__SSE__) || defined(_M_X64) || defined(__x86_64__)
#include <xmmintrin.h>
#define DYN_HAS_SSE 1
static inline unsigned int d_ftz_enter(void){
 unsigned int old=_mm_getcsr();
 _mm_setcsr(old|0x8040u); // FTZ | DAZ
 return old;
}
static inline void d_ftz_exit(unsigned int old){ _mm_setcsr(old); }
#else
#define DYN_HAS_SSE 0
static inline unsigned int d_ftz_enter(void){ return 0; }
static inline void d_ftz_exit(unsigned int old){ (void)old; }
#endif
#define RING 2048
#define MASK (RING-1)
#define TAPS 16
#define PI 3.141592653589793
typedef struct { double b0,b1,b2,a1,a2; } Coeff;
typedef struct { double a,b; } Hist;
struct Thunder{
 int rate,ear,at,delay,tick,period,hold;
 Coeff hp,bp;Hist h[2],b[2];
 float rms,low,peak,quick,lim,goal,slope,boost,want,bass,wantBass;
 float up,down,bassUp,bassDown,rmsRate,fastRate,lowRate,decay,release;
 float ceil,maxBoost,ring[2][RING],weights[3][TAPS];
};
static inline float smooth(float y,float x,float k){
 float v=y+k*(x-y);
#if !DYN_HAS_SSE
 if(fabsf(v)<1e-22f)return 0;
#endif
 return v;
}
static float alpha(double ms,int sr){return (float)-expm1(-1000./(ms*sr));}
static inline double filter(Coeff c,Hist *m,double x){
 double y=c.b0*x+m->a;
 m->a=c.b1*x-c.a1*y+m->b;m->b=c.b2*x-c.a2*y;
#if !DYN_HAS_SSE
 if(fabs(m->a)<1e-26)m->a=0;
 if(fabs(m->b)<1e-26)m->b=0;
#endif
 return y;
}
static Coeff design(int sr,double hz,double q,int highpass){
 double w=2*PI*hz/sr,a=sin(w)/(2*q),c=cos(w),r=1/(1+a);
 double u=highpass?.5*(1+c)*r:a*r;
 return (Coeff){u,highpass?-2*u:0,highpass?u:-u,-2*c*r,(1-a)*r};
}
void thunder_reset(Thunder*s,int sr){
 if(!s)return;
 int ear=s->ear;memset(s,0,sizeof(*s));s->ear=ear;
 s->rate=sr=(sr>=8000&&sr<=384000)?sr:48000;
 s->hp=design(sr,ear?22:75,.70710678,1);
 s->bp=design(sr,ear?92:165,.94,0);
 s->ceil=ear?.75f:.86f;s->maxBoost=ear?1.18f:2.65f;
 s->delay=sr*3/1000+TAPS;s->period=sr/500;
 s->lim=s->goal=s->boost=s->want=1;
 s->up=alpha(350,sr);s->down=alpha(12,sr);
 s->bassUp=alpha(230,sr);s->bassDown=alpha(16,sr);
 s->rmsRate=alpha(260,sr);s->fastRate=alpha(9,sr);s->lowRate=alpha(48,sr);
 s->decay=alpha(400,sr);s->release=alpha(120,sr);
 // Three fractional sample phases plus original samples. The peak detector
 // interpolates only its sidechain. The audio path stays at the host rate.
 for(int p=0;p<3;p++){
  double sum=0;
  for(int i=0;i<TAPS;i++){
   double t=i-7-(p+1)*.25;
   double k=sin(PI*t)/(PI*t)*(.42+.5*cos(PI*t/8)+.08*cos(PI*t/4));
   s->weights[p][i]=(float)k;sum+=k;
  }
  for(int i=0;i<TAPS;i++)s->weights[p][i]/=(float)sum;
 }
}
Thunder *thunder_create(int sr,ThunderMode mode){
 Thunder*s=calloc(1,sizeof *s);
 if(s){s->ear=(int)mode==8;thunder_reset(s,sr);}return s;
}
void thunder_free(Thunder*s){free(s);}
int thunder_latency(const Thunder*s){return s?s->delay:0;}
static float interp(Thunder*s){
 float peak=0;
 for(int p=0;p<3;p++){
  float a=0,b=0;
  for(int i=0;i<TAPS;i++){
   int idx=(s->at+RING-i)&MASK;
   a+=s->weights[p][i]*s->ring[0][idx];b+=s->weights[p][i]*s->ring[1][idx];
  }
  peak=fmaxf(peak,fmaxf(fabsf(a),fabsf(b)));
 }
 return peak;
}
static void control(Thunder*s){
 float amp=sqrtf(fmaxf(s->rms,.58f*s->quick));
 float gate=fminf(1,fmaxf(0,(amp-.0015f)/.0085f));
 // Take the smaller of the RMS budget and decaying peak budget.
 // Loud sources retain unity drive. The limiter handles excess input.
 float target=(s->ear?.115f:.185f)/fmaxf(.0001f,amp);
 float room=.94f*s->ceil/fmaxf(.0001f,s->peak);
 float gain=fminf(s->maxBoost,fminf(room,target));
 s->want=1+gate*fmaxf(0,gain-1);
 // Low-frequency power and sustained limiting both reduce the bell.
 float low=sqrtf(s->low)*s->boost;
 float scale=s->ear?.085f:.103f;
 float load=low/scale;
 float spare=fminf(1,fmaxf(0,(room/s->boost-.92f)*3.5f));
 s->wantBass=(s->ear?.21f:.45f)*gate*spare/(1+load*load);
 if(!s->ear&&low>.19f)s->wantBass-=.30f*fminf(1,(low-.19f)/.20f);
 if(s->lim<.96f){s->want=1;s->wantBass=fminf(0,s->wantBass);}
}
static void protect(Thunder*s,float *x,float *y){
 s->ring[0][s->at]=*x;s->ring[1][s->at]=*y;
 float peak=fmaxf(fabsf(*x),fabsf(*y));
 if(peak>s->ceil*.5f||s->peak*s->boost>s->ceil*.55f)peak=fmaxf(peak,interp(s));
 float need=peak>s->ceil?s->ceil/peak:1.f;
 if(need<s->lim){
  s->slope=fmaxf(s->slope,(s->lim-need)/(s->delay-TAPS));
  s->goal=fminf(s->goal,need);s->hold=s->delay+s->rate/125;
 }
 if(s->slope>0){
  s->lim=fmaxf(s->goal,s->lim-s->slope);
  if(s->lim<=s->goal)s->slope=0;
 }else if(s->hold>0)s->hold--;
 else{s->goal=1;s->lim=smooth(s->lim,1,s->release);}
 int idx=(s->at+RING-s->delay)&MASK;
 s->at=(s->at+1)&MASK;
 *x=s->ring[0][idx];*y=s->ring[1][idx];
 float pk=fmaxf(fabsf(*x),fabsf(*y));
 if(pk*s->lim>s->ceil){s->goal=s->lim=s->ceil/pk;s->hold=s->delay;s->slope=0;}
 *x*=s->lim;*y*=s->lim;
}
static inline float clean(float x){return x>=-32.f&&x<=32.f?x:0;}
void thunder_process(Thunder*s,const float*l,const float*r,float*a,float*b,int n,int add){
 if(!s||!a||!b||n<=0)return;
 unsigned int mxcsr=d_ftz_enter();
 for(int i=0;i<n;i++){
  float x=filter(s->hp,s->h,clean(l?l[i]:0)),y=filter(s->hp,s->h+1,clean(r?r[i]:0));
  float u=filter(s->bp,s->b,x),v=filter(s->bp,s->b+1,y);
  s->low=smooth(s->low,.5f*(u*u+v*v),s->lowRate);
  s->bass=smooth(s->bass,s->wantBass,s->wantBass<s->bass?s->bassDown:s->bassUp);
  x+=s->bass*u;y+=s->bass*v;
  float e=.5f*(x*x+y*y);
  s->rms=smooth(s->rms,e,s->rmsRate);s->quick=smooth(s->quick,e,s->fastRate);
  s->peak=fmaxf(fmaxf(fabsf(x),fabsf(y)),smooth(s->peak,0,s->decay));
  if(++s->tick==s->period){control(s);s->tick=0;}
  s->boost=smooth(s->boost,s->want,s->want<s->boost?s->down:s->up);
  x*=s->boost;y*=s->boost;protect(s,&x,&y);
  a[i]=(add?a[i]:0)+x;b[i]=(add?b[i]:0)+y;
 }
 d_ftz_exit(mxcsr);
}
