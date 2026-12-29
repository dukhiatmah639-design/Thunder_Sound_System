#include "virtual.c"
#include <assert.h>
#include <stdio.h>
int main(void){
 int rates[]={8000,24000,44100,48000,96000,192000,384000};
 for(int i=0;i<7;i++){
 Thunder*s=thunder_create(rates[i],T_IEM);float l[8192]={1},r[8192]={0},a[8192],b[8192];
 thunder_process(s,l,r,a,b,8192,0);
 assert(b[0]<0&&b[s->ear]>0&&b[s->r1]<-.001f&&b[s->r2]>.001f&&b[s->r3]<-.001f&&b[s->r4]>.001f);
 assert(s->r4<N);
 thunder_reset(s,rates[i]);thunder_process(s,r,l,r,l,8192,0);
 for(int k=0;k<8192;k++)assert(l[k]==a[k]&&r[k]==b[k]);
 thunder_reset(s,rates[i]);thunder_process(s,l,l,a,b,8192,0);
 for(int k=0;k<8192;k++)assert(a[k]==b[k]);
 thunder_reset(s,rates[i]);
 for(int k=0;k<8192;k++){l[k]=8*sinf(.17f*k);r[k]=-5*cosf(.23f*k);}
 thunder_process(s,l,r,a,b,8192,0);
 for(int k=0;k<8192;k++)assert(fabsf(a[k])<=.98501f&&fabsf(b[k])<=.98501f);
 thunder_reset(s,rates[i]);assert(linked(s,.89f)==1);
 float prev=linked(s,3);assert(prev<.34f);
 float next=linked(s,0);assert(next>prev&&next-prev<.002);
 thunder_free(s);
 }
 puts("Spatial stage: 7 rates, binaural delay, reflection taps, channel symmetry and mono centering, overload and gain recovery passed.");
}
