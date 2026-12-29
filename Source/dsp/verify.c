// Standalone unit tests. Build with cc -O2 verify.c -lm -o verify
#include "thunder.c"
#include <assert.h>
#include <stdio.h>
#include <stdint.h>
static unsigned seed=4711;
static float noise(void){seed=1664525U*seed+1013904223U;return (float)(seed>>8)/8388608.f-1;}
static void response(int rate){
 Thunder *s=thunder_create(rate,T_AUTO);
 double maxerr=0;
 // Broadband impulse response of the crossover alone, no HP or processors.
 double freqs[]={20,60,170,330,650,1100,2200,4000,4600,6500,8800,15200,20000};
 for(int i=0;i<13;i++){
  if(freqs[i]>=rate*.5)continue;
  thunder_reset(s,rate);
  double re=0,im=0;
  for(int k=0;k<rate/12;k++){
   float b[4];bank(s,s->path,k==0,b);double y=b[0]+b[1]+b[2]+b[3],a=6.283185307179586*freqs[i]*k/rate;
   re+=y*cos(a);im+=y*sin(a);
  }
  maxerr=fmax(maxerr,fabs(20*log10(hypot(re,im))));
 }
 assert(maxerr<.001);printf("Neutral crossover: %d Hz, max sampled error %.7f dB\n",rate,maxerr);
 thunder_free(s);
}
static void check(int mode,int rate){
 Thunder *s=thunder_create(rate,mode);assert(s);
 assert(thunder_latency(s)==(mode==T_GAME?0:rate/1000));
 float l[4096],r[4096],a[4096],b[4096];
 for(int i=0;i<4096;i++){
  l[i]=noise()*((i%101==0)?15:.61f);r[i]=noise()*2;
 }
 l[300]=NAN;r[610]=-INFINITY;l[1640]=INFINITY;
 thunder_process(s,l,r,a,b,4096,0);
 thunder_reset(s,rate);
 for(int k=0;k<4096;){
  int n=1+(k*59)%503;if(k+n>4096)n=4096-k;
  thunder_process(s,l+k,r+k,l+k,r+k,n,0);k+=n;
 }
 for(int i=0;i<4096;i++){
  assert(a[i]==l[i]&&b[i]==r[i]);
  assert(fabsf(a[i])<=s->ceiling+.00001f&&fabsf(b[i])<=s->ceiling+.00001f);
 }
 thunder_reset(s,rate);thunder_process(s,NULL,NULL,a,b,4096,0);
 for(int i=0;i<4096;i++){assert(!a[i]&&!b[i]);l[i]=r[i]=.22f*noise();}
 thunder_process(s,l,r,a,b,4096,0);
 for(int i=0;i<4096;i++)assert(a[i]==b[i]);
 for(int i=0;i<4096;i++)r[i]=-l[i];
 thunder_reset(s,rate);thunder_process(s,l,r,a,b,4096,0);
 for(int i=0;i<4096;i++)assert(a[i]==-b[i]);
 thunder_free(s);
}
static double signal(int mode,int hz,int phase,float amp){
 Thunder *s=thunder_create(48000,mode);float a[480],b[480];double en=0,ref=0;
 for(int t=0;t<200;t++){
  for(int k=0;k<480;k++){
   a[k]=amp*sinf((t*480+k)*6.283185307179586*hz/48000);
   b[k]=phase*a[k];if(t>=150)ref+=a[k]*a[k];
  }
  thunder_process(s,a,b,a,b,480,0);
  if(t>=150)for(int k=0;k<480;k++)en+=a[k]*a[k];
 }
 if(mode==T_AUTO&&hz==1000&&amp>.05f){if(phase==1)assert(s->voice>.29f);else assert(s->voice<.01f);}
 thunder_free(s);return 10*log10(en/ref);
}
int main(void){
 int rates[]={8000,24000,44100,48000,88200,96000,192000,384000};
 for(int i=0;i<8;i++){
  response(rates[i]);for(int p=0;p<T_COUNT;p++)check(p,rates[i]);
 }
 puts("48 mode/rate pairs passed: sample ceiling, silence, nonfinite input, reset, mono, side, in-place and variable blocks.");
 puts("Steady 1 kHz sine at -20 dBFS peak, 48 kHz. RMS change in dB. Pure side = inverted right channel.");
 for(int p=0;p<T_COUNT;p++){
  double c=signal(p,1000,1,.1f),w=signal(p,1000,-1,.1f);
  printf("%s: mono %+.2f, pure side %+.2f\n",(const char*[]){"Game","Movie","Music","Voice","Auto","IEM"}[p],c,w);
  if(p==T_VOICE)assert(c-w>4);
  if(p==T_GAME)assert(w>c);
 }
 puts("PASS");
}
