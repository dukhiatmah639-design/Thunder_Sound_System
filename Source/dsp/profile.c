#include "params.h"
// Thunder stereo leveler. No SDK dependency. 64-bit VST-compatible C ABI.
#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>
#include <math.h>
#ifndef MAXGAIN
#define MAXGAIN 2.24f
#endif
typedef struct Effect Effect;
typedef intptr_t (*Dispatch)(Effect*,int,int,intptr_t,void*,float);
typedef void (*Process)(Effect*,float**,float**,int);
struct Effect {
 int magic;
 Dispatch dispatch; Process process;
 void (*set)(Effect*,int,float);
 float (*get)(Effect*,int);
 int programs,params,in,out,flags;
 void *res1,*res2;
 int delay,q1,q2;float ratio;void *object,*user;
 int id,version;Process replace;void *dbl;char future[56];
};
_Static_assert(sizeof(Effect)==192,"x64 only");
typedef struct {Effect fx;float sr,energy,gain,guard,lo,hi,center,band,side,fast,voice,impact;} State;
static void reset(State *s){s->lo=s->hi=s->center=s->band=s->side=s->fast=s->voice=s->impact=s->energy=0;s->gain=1;s->guard=1;}
static void text(char *p,const char *v){if(p){while(*v)*p++=*v++;*p=0;}}
static intptr_t dispatch(Effect*f,int op,int i,intptr_t n,void*ptr,float x){
 State*s=(State*)f;
 switch(op){
 case 0:return 1;
 case 1:free(s);return 1;
 case 5:text(ptr,"Level");return 1;
 case 10:if(x>=8000&&x<=768000)s->sr=x;return 1;
 case 11:return 1;
 case 12:reset(s);return 1;
 case 35:return 1;
 case 45:case 48:text(ptr,"Thunder Profile");return 1;
 case 47:text(ptr,"Thunder");return 1;
 case 49:return 1000;
 case 58:return 2400;
 default:return 0;
 }
}
static void set(Effect*f,int n,float a){}
static float get(Effect*f,int n){return 0;}
static float sample(float a){return a>=-64&&a<=64?a:0;}
static void run(Effect*f,float **in,float **out,int count,int add){
 if(!in||!out||!out[0]||!out[1])return;
 State*s=(State*)f;
 const float attack=1.f/(.008f*s->sr),release=1.f/(.24f*s->sr),rise=1.f/(.1f*s->sr),recover=1.f/(.052f*s->sr);
 const float low=1-expf(-6.2831853f*320/s->sr), high=1-expf(-6.2831853f*3800/s->sr);
 const float track=1/(.17f*s->sr),blend=1/(.42f*s->sr);
 for(int i=0;i<count;i++){
 float l=in[0]?sample(in[0][i]):0,r=in[1]?sample(in[1][i]):0;
 float mid=(l+r)*.5f,side=(l-r)*.5f;
 s->lo+=low*(mid-s->lo);s->hi+=high*(mid-s->hi);
 float band=s->hi-s->lo;
 float e=mid*mid+side*side;
 float dialog=DIALOG/16.f,level=LEVEL/7.f,width=SPACE*(.18f+WIDTH/960.f);
 #if MODE == 4
 // Classify sound texture, not the foreground program. Smooth transitions.
 s->center+=track*(mid*mid-s->center);
 s->side+=track*(side*side-s->side);
 s->band+=track*(band*band-s->band);
 s->fast+=(e-s->fast)/(.007f*s->sr);
 float speech=(s->center>.000002f && s->band>.46f*s->center && s->side<.12f*s->center);
 float hit=s->fast>3.5f*(s->center+s->side+.00001f);
 s->voice+=blend*(speech-s->voice);
 s->impact+=(hit-s->impact)*(hit?attack:blend);
 dialog*=s->voice;level*=.7f+.3f*s->voice;
 width*= (1-s->voice)*(.4f+.6f*s->impact);
 #endif
 mid+=.55f*dialog*band;
 side*=1+width;
 l=mid+side;r=mid-side;
 e=mid*mid+side*side;
 s->energy+=(e-s->energy)*(e>s->energy?attack:release);
 if(s->energy<1e-20f)s->energy=0;
 float target=1+level*1.24f*(s->energy/(s->energy+.000015f))*(.045f/(.045f+s->energy));
 s->gain+=(target-s->gain)*(target<s->gain?attack:rise);
 float peak=fmaxf(fabsf(l),fabsf(r))*s->gain;
 float guard=peak>.88f?.88f/peak:1.f;
 if(guard<s->guard)s->guard=guard;else s->guard+=(guard-s->guard)*recover;
 float factor=s->gain*s->guard;
 out[0][i]=(add?out[0][i]:0)+l*factor;
 out[1][i]=(add?out[1][i]:0)+r*factor;
 }
}
static void replace(Effect*f,float**a,float**b,int n){run(f,a,b,n,0);}
static void add(Effect*f,float**a,float**b,int n){run(f,a,b,n,1);}
#ifdef _WIN32
__declspec(dllexport)
#endif
Effect *VSTPluginMain(Dispatch host){
 State*s=calloc(1,sizeof(*s));if(!s)return NULL;
 s->sr=48000;reset(s);
 Effect*f=&s->fx; f->magic=0x56737450;f->dispatch=dispatch;f->process=add;f->set=set;f->get=get;
 f->programs=1;f->in=f->out=2;f->flags=16;f->ratio=1;f->id=0x54485230+MODE;f->version=1000;f->replace=replace;
 return f;
}
