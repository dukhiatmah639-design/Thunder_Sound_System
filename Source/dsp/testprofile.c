#include "profile.c"
#include <assert.h>
#include <stdio.h>
int main(){
for(int sr=24000;sr<=96000;sr*=2){
 Effect*f=VSTPluginMain(NULL);f->dispatch(f,10,0,0,NULL,sr);
 State*s=(State*)f;
 float l[128],r[128],*b[]={l,r};
 for(int k=0;k<4;k++){
 double power=0;
 for(int j=0;j<3*sr;j+=128){
 for(int i=0;i<128;i++){l[i]=(float[]){0,.1,.1,2}[k]*sinf(6.2831853f*930*(j+i)/sr);r[i]=k==2?-l[i]:l[i];}
 f->replace(f,b,b,128);
 for(int i=0;i<128;i++){assert(isfinite(l[i])&&isfinite(r[i])&&fabs(l[i])<.881&&fabs(r[i])<.881);power+=l[i]*l[i];}
 }
 if(k==0)assert(power==0);
 if(MODE==4&&k==1)assert(s->voice>.95);
 if(MODE==4&&k==2)assert(s->voice<.05);
 if(sr==48000)printf("%d %d rms=%.4f speech=%.3f\n",MODE,k,sqrt(power/(3*sr)),s->voice);
 }
 f->dispatch(f,1,0,0,NULL,0);
}}
