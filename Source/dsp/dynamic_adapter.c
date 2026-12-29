// Thin x64 stereo plugin wrapper. No device, registry, network or file access.
#include <stdint.h>
#include <stddef.h>
#include <stdlib.h>
#include "thunder.h"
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
_Static_assert(sizeof(Effect)==192 && offsetof(Effect,replace)==120,"x64 only");
typedef struct {Effect fx; int sr; Thunder *core;} Plugin;
#ifdef GENTLE
#define EAR_NAME "Dynamic Gentle"
#else
#define EAR_NAME "Dynamic Earphones"
#endif
static const char *names[]={"Thunder Game","Thunder Movie","Thunder Music","Thunder Voice","Thunder Auto","Thunder IEM","Thunder Virtual","Dynamic Speakers",EAR_NAME};
static int text(char *p,const char *v){
 if(!p)return 0;
 while(*v)*p++=*v++;
 *p=0;return 1;
}
static intptr_t dispatch(Effect*f,int op,int i,intptr_t n,void*ptr,float x){
 Plugin*s=(Plugin*)f;
 switch(op){
 case 0:return 1;
 case 1:thunder_free(s->core);free(s);return 1;
 case 5:return text(ptr,names[MODE]);
 case 10:
   if(!(x>=8000&&x<=384000))return 0;
   s->sr=(int)(x+.5f);
   thunder_reset(s->core,s->sr);
   f->delay=thunder_latency(s->core);return 1;
 case 11:return 1;
 case 12:thunder_reset(s->core,s->sr);return 1;
 case 35:return 1;
 case 45:case 48:return text(ptr,names[MODE]);
 case 47:return text(ptr,"Thunder");
 case 49:return 2000;
 case 58:return 2400;
 default:return 0;
 }
}
static void set(Effect*f,int n,float a){}
static float get(Effect*f,int n){return 0;}
static void run(Effect*f,float **in,float **out,int n,int add){
 if(!out)return;
 thunder_process(((Plugin*)f)->core,in?in[0]:NULL,in?in[1]:NULL,out[0],out[1],n,add);
}
static void replace(Effect*f,float**a,float**b,int n){run(f,a,b,n,0);}
static void add(Effect*f,float**a,float**b,int n){run(f,a,b,n,1);}
#ifdef _WIN32
__declspec(dllexport)
#endif
Effect *VSTPluginMain(Dispatch host){
 Plugin*s=calloc(1,sizeof(*s));if(!s)return NULL;
 s->sr=48000;s->core=thunder_create(s->sr,MODE);
 if(!s->core){free(s);return NULL;}
 Effect*f=&s->fx;f->magic=0x56737450;f->dispatch=dispatch;f->process=add;f->set=set;f->get=get;
 f->programs=1;f->in=f->out=2;f->flags=16;f->ratio=1;f->delay=thunder_latency(s->core);
 f->id=0x54483430+MODE; 
#ifdef GENTLE
 f->id=0x54484734;
#endif
 f->version=2200;f->replace=replace;
 return f;
}
