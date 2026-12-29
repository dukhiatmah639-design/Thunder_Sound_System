// Wave Audio stereo leveler. No SDK dependency. 64-bit VST-compatible C ABI.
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
typedef struct {Effect fx;float sr,energy,gain,guard;} State;
static void reset(State *s){s->energy=0;s->gain=1;s->guard=1;}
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
 case 45:case 48:text(ptr,"Wave Level");return 1;
 case 47:text(ptr,"Wave Audio");return 1;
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
 const float attack=1.f/(.012f*s->sr),release=1.f/(.32f*s->sr),rise=1.f/(.15f*s->sr),recover=1.f/(.085f*s->sr);
 for(int i=0;i<count;i++){
 float l=in[0]?sample(in[0][i]):0,r=in[1]?sample(in[1][i]):0;
 float e=(l*l+r*r)*.5f;
 s->energy+=(e-s->energy)*(e>s->energy?attack:release);
 if(s->energy<1e-20f)s->energy=0;
 // Boost quiet programme material, avoid lifting near-silence.
 float target=1+(MAXGAIN-1)*(s->energy/(s->energy+0.000001f))*(0.016f/(0.016f+s->energy));
 s->gain+=(target-s->gain)*(target<s->gain?attack:rise);
 float peak=fmaxf(fabsf(l),fabsf(r))*s->gain;
 float guard=peak>.89f?.89f/peak:1;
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
 f->programs=1;f->in=f->out=2;f->flags=16;f->ratio=1;f->id=MAXGAIN>2?0x574c7633:0x574c7634;f->version=1000;f->replace=replace;
 return f;
}
