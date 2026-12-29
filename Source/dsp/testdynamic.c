#include "dynamic.c"
#include <stdio.h>
#include <assert.h>
static const double k=2*PI/48000;
static double steady(int m,int hz,float amp){
 Thunder*s=thunder_create(48000,m);
 float a[480],b[480];
 double out=0,in=0,r=0,q=0;float peak=0;
 for(int j=0;j<400;j++){
  for(int i=0;i<480;i++)a[i]=b[i]=amp*sin(k*(480*j+i)*hz);
  thunder_process(s,a,b,a,b,480,0);
  for(int i=0;i<480;i++){
   assert(a[i]==b[i]&&fabsf(a[i])<=s->ceil+.000001f);
   peak=fmaxf(peak,fabsf(a[i]));
   if(j>=300){
    double w=k*(480*j+i)*hz;
    out+=a[i]*a[i];in+=amp*amp*sin(w)*sin(w);
    r+=a[i]*sin(w);q+=a[i]*cos(w);
   }
  }
 }
 double db=10*log10(out/in);
 double residue=sqrt(fmax(0,1-2*(r*r+q*q)/(48000*out)));
 printf("mode %d, %4d Hz, input peak %.2f: RMS change %+.2f dB, peak %.4f, residual %.4f%%\n",m,hz,amp,db,peak,100*residue);
 assert(residue<.01);
 thunder_free(s);return db;
}
int main(void){
 for(int m=7;m<=8;m++){
  double quiet=steady(m,1000,.04), hot=steady(m,1000,.98),bass=steady(m,m==7?165:78,.04);
  assert(quiet>(m==7?7:.9)&&hot<0&&bass>quiet+.8);
  steady(m,m==7?165:78,.25);
  steady(m,1000,.2);
  if(m==7)assert(steady(m,30,.04)<0);
  int rates[]={8000,24000,44100,48000,88200,96000,192000,384000};
  for(int i=0;i<8;i++){
   Thunder*s=thunder_create(rates[i],m);
   assert(s->delay<RING);
   float a[8192],b[8192],x[8192],y[8192];unsigned seed=42;
   for(int j=0;j<8192;j++){
    seed=seed*1664525u+1013904223u;
    a[j]=.02f*(float)((int)(seed>>24)-128);b[j]=j%303==0?10.f:-.4f*a[j];
   }
   a[14]=NAN;b[41]=INFINITY;
   thunder_process(s,a,b,x,y,8192,0);
   thunder_reset(s,rates[i]);
   for(int j=0;j<8192;j+=64)thunder_process(s,a+j,b+j,a+j,b+j,64,0);
   for(int j=0;j<8192;j++){
    assert(a[j]==x[j]&&b[j]==y[j]);
    assert(fabsf(x[j])<=s->ceil+.00001f&&fabsf(y[j])<=s->ceil+.00001f);
   }
   thunder_reset(s,rates[i]);thunder_process(s,NULL,NULL,x,y,8192,0);
   for(int j=0;j<8192;j++)assert(x[j]==0&&y[j]==0);
   thunder_free(s);
  }
 }
 puts("PASS. 16 mode/rate stress cases. Measurements before app EQ or virtual processing.");
}
