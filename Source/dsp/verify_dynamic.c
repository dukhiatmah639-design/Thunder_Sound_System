// Use a minimal test host to compare plugin callbacks with the native processor.
#include "dynamic_adapter.c"
#include <math.h>
#include <assert.h>
#include <stdio.h>
int main(void){
 Effect *f=VSTPluginMain(NULL);assert(f&&f->in==2&&f->out==2&&f->magic==0x56737450);
 assert(f->dispatch(f,0,0,0,NULL,0));
 char name[64]={0};assert(f->dispatch(f,45,0,0,name,0));
 int rates[]={44100,48000,96000};
 for(int i=0;i<3;i++){
  Thunder *ref=thunder_create(rates[i],MODE);assert(ref);
  f->dispatch(f,10,0,0,NULL,rates[i]);f->dispatch(f,11,0,127,NULL,0);
  f->dispatch(f,12,0,1,NULL,0);assert(f->delay==thunder_latency(ref));
  float a[127],b[127],c[127],d[127],*buf[]={a,b};
  for(int j=0;j<512;j++){
   for(int k=0;k<127;k++){a[k]=.2f*sinf((127*j+k)*.07f);b[k]=.4f*cosf((127*j+k)*.071f);}
   thunder_process(ref,a,b,c,d,127,0);
   f->replace(f,buf,buf,127);
   for(int k=0;k<127;k++){assert(isfinite(a[k])&&a[k]==c[k]&&b[k]==d[k]);}
  }
  f->dispatch(f,12,0,0,NULL,0);
  thunder_free(ref);
 }
 printf("%s: host callbacks match direct output at 44.1, 48 and 96 kHz.\n",name);
 f->dispatch(f,1,0,0,NULL,0);
}
