// Thunder 2 stereo DSP. All coefficients and buffers belong to one stream.
// No file access, allocation or locks in the audio callback.
#include "thunder.h"
#include "fixed.h"
#include <stdlib.h>
#include <string.h>
#include <math.h>
#if defined(__SSE__) || defined(_M_X64) || defined(__x86_64__)
#include <xmmintrin.h>
#define THUNDER_HAS_SSE 1
static inline unsigned int ftz_enter(void){
 unsigned int old=_mm_getcsr();
 _mm_setcsr(old|0x8040u); // FTZ | DAZ
 return old;
}
static inline void ftz_exit(unsigned int old){ _mm_setcsr(old); }
#else
#define THUNDER_HAS_SSE 0
static inline unsigned int ftz_enter(void){ return 0; }
static inline void ftz_exit(unsigned int old){ (void)old; }
#endif

typedef struct { double b0,b1,b2,a1,a2; } Filter;
typedef struct { double d1,d2; } Memory;
typedef struct { Filter lp,hp,ap; } Cross;
typedef struct { Memory lp[2],hp[2]; } Branch;
typedef struct { Branch branch[3]; Memory phase[2], rumble; } Path;
typedef struct { float tone[4], amount, presence, width, deess; } Tuning;
// Gains are linear. IEM Pro combines sub-bass punch, clean low-mids,
// center vocal clarity, airy treble, and controlled upward loudness.
static Tuning preset(ThunderMode mode){
 if(mode==T_IEM)return (Tuning){{1.22f,.88f,1.18f,1.12f},.58f,.24f,.22f,.34f};
 const int *v=tuning[mode];
 // Original control units map to bounded linear amounts in Thunder.
 Tuning t={{1,1,1,1},v[1]/7.f,.50f*v[0]/16.f,v[3]*(.16f+.12f*v[4]/96.f),.15f};
 if(mode==T_GAME){t.tone[0]=1.08f;t.tone[1]=.90f;t.tone[2]=1.22f;t.tone[3]=1.12f;t.amount=.32f;t.presence=.20f;t.width=.28f;}
 if(mode==T_VOICE){t.tone[0]=.65f;t.tone[1]=.86f;t.tone[2]=1.07f;t.tone[3]=.93f;t.width=-.21f;t.deess=.50f;}
 if(mode==T_MOVIE||mode==T_AUTO)t.deess=.32f;
 return t;
}
#define CAP 512
struct Thunder {
 ThunderMode mode;
 Tuning settings; Filter shelves[19];Memory eqmem[2][19];int count;double pre;
 int rate,tick,period,delay,pos,hold;
 Cross x[3]; Filter hp; Path path[2];
 float band[4],center,side,fast,slow;
 float gain[4],target[4],voice,wide,wantVoice,wantWide;
 float sense,follow,burst,reduce,restore,shape,release;
 float ring[2][CAP],limit,ceiling,floorGain,step;
 float vbLp,vbHp,vbLpK,vbHpK,vbMix;
};
static float unit(float x){return x<0?0:x>1?1:x;}
static float clean(float x){return x>=-32.f&&x<=32.f?x:0.f;}
static float follow(float x,float y,float k){
 float z=x+k*(y-x);return fabsf(z)<1e-24f?0.f:z;
}
static float coeff(double ms,int rate){return (float)-expm1(-1000.0/(ms*rate));}

static Cross cross(double f,int sr){
 double w=tan(3.141592653589793*f/sr),a=w*w,h=sqrt(2.)*w,q=1/(1+h+a);
 double a1=2*(a-1)*q,a2=(1-h+a)*q;
 Cross r={{a*q,2*a*q,a*q,a1,a2},{q,-2*q,q,a1,a2},{a2,a1,1,a1,a2}};
 return r;
}
static inline double biquad(const Filter *c,Memory *m,double x){
 double y=c->b0*x+m->d1;
 m->d1=c->b1*x-c->a1*y+m->d2;
 m->d2=c->b2*x-c->a2*y;
#if !THUNDER_HAS_SSE
 if(fabs(m->d1)<1e-28)m->d1=0;
 if(fabs(m->d2)<1e-28)m->d2=0;
#endif
 return y;
}
static inline void split(const Cross *c,Branch *p,double x,double *l,double *h){
 *l=biquad(&c->lp,p->lp+1,biquad(&c->lp,p->lp,x));
 *h=biquad(&c->hp,p->hp+1,biquad(&c->hp,p->hp,x));
}
// Fourth-order Linkwitz-Riley tree. Opposite branch all-passes compensate the
// phase of the sibling split so the neutral sum has flat magnitude.
static void bank(Thunder *s,Path *p,double x,float *b){
 double lo,hi,y[4];
 split(s->x+1,p->branch+1,x,&lo,&hi);
 lo=biquad(&s->x[2].ap,p->phase,lo);
 hi=biquad(&s->x[0].ap,p->phase+1,hi);
 split(s->x,p->branch,lo,y,y+1);
 split(s->x+2,p->branch+2,hi,y+2,y+3);
 for(int j=0;j<4;j++)b[j]=(float)y[j];
}
// Smooth steps at geometric midpoints approximate the 20-band EQ without
// treating raw intelligent-EQ codes as gains. Keep the same filters on L and R.
static void tone_setup(Thunder *s){
 s->pre=1;
 if(s->mode==T_IEM)return;
 double depth=tuning[s->mode][2]/10.;
 if(depth==0)return;
 const int *freq=(s->rate%44100==0)?freq44100:freq48000;
 s->pre=pow(10.,depth*balanced[0]/20.);
 for(int j=1;j<20;j++){
   double diff=depth*(balanced[j]-balanced[j-1]);
   if(fabs(diff)<0.01)continue;
   double hz=sqrt((double)freq[j]*freq[j-1]);
   if(hz>.46*s->rate)break;
   double w=6.283185307179586*hz/s->rate;
   double A=pow(10.,diff/40.);
   double P=A+1,M=A-1,c=cos(w),a=sin(w)*sqrt(2*A);
   double norm=1/(P-M*c+a);
   s->shelves[s->count++]=(Filter){A*(P+M*c+a)*norm,-2*A*(M+P*c)*norm,
     A*(P+M*c-a)*norm,2*(M-P*c)*norm,(P-M*c-a)*norm};
 }
}
static double tone_apply(Thunder *s,int ch,double x){
 x*=s->pre;
 for(int j=0;j<s->count;j++)x=biquad(&s->shelves[j],&s->eqmem[ch][j],x);
 return x;
}
void thunder_reset(Thunder *s,int rate){
 if(!s)return;
 ThunderMode mode=s->mode;
 memset(s,0,sizeof(*s));
 s->mode=mode;
 s->rate=rate=rate<8000||rate>384000?48000:rate;
 s->settings=preset(mode);tone_setup(s);
 s->x[0]=cross(170,rate);s->x[1]=cross(650,rate);s->x[2]=cross(fmin(4600,.40*rate),rate);
 s->hp=cross(mode==T_IEM?16:mode==T_VOICE?92:38,rate).hp;
 s->period=rate/500; // 2 ms analysis frames
 s->delay=mode==T_GAME?0:rate/1000;
 s->limit=s->floorGain=1;s->ceiling=mode==T_IEM?.86f:.88f;
 s->vbLpK=coeff(1000.0/(6.2831853*95.0),rate);
 s->vbHpK=coeff(1000.0/(6.2831853*72.0),rate);
 s->vbMix=(mode==T_IEM)?.26f:(mode==T_MOVIE||mode==T_AUTO?.16f:(mode==T_GAME?.14f:0.f));
 s->sense=coeff(65,rate);s->follow=coeff(210,rate);s->burst=coeff(6,rate);
 s->reduce=coeff(10,rate);s->restore=coeff(210,rate);s->shape=coeff(130,rate);
 s->release=coeff(85,rate);
 for(int i=0;i<4;i++)s->target[i]=s->gain[i]=s->settings.tone[i];
}
Thunder *thunder_create(int sr,ThunderMode mode){
 if((unsigned)mode>=T_COUNT)return NULL;
 Thunder *s=calloc(1,sizeof(*s));if(s){s->mode=mode;thunder_reset(s,sr);}return s;
}
void thunder_free(Thunder *s){free(s);}
int thunder_latency(const Thunder *s){return s?s->delay:0;}

static void analyze(Thunder *s){
 const Tuning *p=&s->settings;
 float e=1e-9f;for(int j=0;j<4;j++)e+=s->band[j];
 // Speech-like content: center coherence in the presence band plus spectral balance.
 float focus=unit((s->center/(s->center+s->side+1e-9f)-.54f)*2.6f);
 float vocal=focus*unit((s->band[2]/e-.18f)*2.3f)*unit(e/.00004f);
 float impact=unit((s->fast/(s->slow+.00005f)-1.6f)*.36f);
 float amount=p->amount,clarity=p->presence,width=p->width;
 if(s->mode==T_AUTO){
  amount*=.76f+.24f*vocal;
  clarity*=vocal;
  width*=1-.82f*vocal;
  width+=.06f*impact;
 }
 s->wantVoice=clarity*(.28f+.72f*focus);
 s->wantWide=width;
 // A shared, gated lift with per-band downward compensation. Short attacks
 // preserve the first edge of drum hits; a slower recovery avoids pumping.
 float gate=s->slow/(s->slow+.000018f);
 float lift=amount*gate*(1.48f/(1+sqrtf(s->slow)*4.6f))*(1-.42f*impact);
 const float ref[4]={.025f,.022f,.018f,.009f};
 float hiss=unit((s->band[3]/e-.28f)*1.8f)*unit(s->band[3]/.001f);
 for(int i=0;i<4;i++){
  float excess=s->band[i]/ref[i];
  float compression=1/sqrtf(1+amount*.34f*excess);
  float extra=lift/(1+.58f*excess);
  if(i==0)extra*=.60f;
  if(i==3)extra*=.72f;
  float t=p->tone[i]*(1+extra)*compression;
  if(i==3)t*=1-p->deess*hiss;
  if(i==1)t*=1-.16f*s->wantVoice;
  if(i==0&&s->mode==T_AUTO)t*=1-.21f*vocal;
  s->target[i]=t;
 }
}
// Fixed-size delay and a linearly descending gain ramp. An earlier peak cannot
// lose its protection to a later one. Both channels always use the same gain.
static void limit(Thunder *s,float *l,float *r){
 float peak=fmaxf(fabsf(*l),fabsf(*r));
 float target=peak>s->ceiling?s->ceiling/peak:1.f;
 if(!s->delay){
  if(target<s->limit){s->limit=target;s->hold=s->rate/400;}
  else if(s->hold>0)s->hold--;
  else s->limit=follow(s->limit,1,s->release);
 }else{
  int pos=s->pos;
  float a=s->ring[0][pos],b=s->ring[1][pos];
  s->ring[0][pos]=*l;s->ring[1][pos]=*r;
  s->pos=pos+1==s->delay?0:pos+1;
  *l=a;*r=b;
  if(target<s->limit){
   s->step=fmaxf(s->step,(s->limit-target)/s->delay);
   s->floorGain=fminf(s->floorGain,target);
   s->hold=s->delay+s->rate/400;
  }
  if(s->step>0){
   s->limit=fmaxf(s->floorGain,s->limit-s->step);
   if(s->limit<=s->floorGain)s->step=0;
  }else if(s->hold>0)s->hold--;
  else {s->floorGain=1;s->limit=follow(s->limit,1,s->release);}
 }
 float out=fmaxf(fabsf(*l),fabsf(*r));
 if(out*s->limit>s->ceiling){s->limit=s->ceiling/out;s->floorGain=fminf(s->floorGain,s->limit);s->step=0;s->hold=s->delay+s->rate/400;}
 *l*=s->limit;*r*=s->limit;
}
void thunder_process(Thunder*s,const float*l,const float*r,float*ol,float*orr,int n,int add){
 if(!s||!ol||!orr||n<=0)return;
 unsigned int mxcsr=ftz_enter();
 for(int k=0;k<n;k++){
  float a=clean(l?l[k]:0),b=clean(r?r[k]:0);
  a=(float)tone_apply(s,0,a); b=(float)tone_apply(s,1,b);
  float mid[4],side[4];
  bank(s,s->path,biquad(&s->hp,&s->path[0].rumble,.5*(a+b)),mid);
  bank(s,s->path+1,biquad(&s->hp,&s->path[1].rumble,.5*(a-b)),side);
  float total=0;
  for(int i=0;i<4;i++){
   float e=mid[i]*mid[i]+side[i]*side[i];total+=e;
   s->band[i]=follow(s->band[i],e,s->sense);
   s->gain[i]=follow(s->gain[i],s->target[i],s->target[i]<s->gain[i]?s->reduce:s->restore);
  }
  s->center=follow(s->center,mid[2]*mid[2],s->sense);
  s->side=follow(s->side,side[2]*side[2],s->sense);
  s->fast=follow(s->fast,total,s->burst);
  s->slow=follow(s->slow,total,s->follow);
  if(++s->tick>=s->period){analyze(s);s->tick=0;}
  s->voice=follow(s->voice,s->wantVoice,s->shape);
  s->wide=follow(s->wide,s->wantWide,s->shape);
  float m=0,w=0;
  const float width[4]={0,.32f,1,.66f};
  for(int i=0;i<4;i++){
   m+=s->gain[i]*mid[i]*(i==2?1+s->voice:1);
   w+=s->gain[i]*side[i]*(1+width[i]*s->wide);
  }
  a=m+w;b=m-w;
  if(s->vbMix>0.f){
   float sub=.5f*(a+b);
   s->vbLp=follow(s->vbLp,sub,s->vbLpK);
   float drive=tanhf(s->vbLp*2.8f)-s->vbLp;
   s->vbHp=follow(s->vbHp,drive,s->vbHpK);
   float harm=(drive-s->vbHp)*s->vbMix;
   a+=harm;b+=harm;
  }
  limit(s,&a,&b);
  ol[k]=(add?ol[k]:0)+a;orr[k]=(add?orr[k]:0)+b;
 }
 ftz_exit(mxcsr);
}
