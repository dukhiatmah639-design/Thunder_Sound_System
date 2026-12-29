#include "level.c"
#include <assert.h>
#include <stdio.h>
int main(){
 for(int sr=24000;sr<=96000;sr*=2){
 Effect*f=VSTPluginMain(0);assert(f&&f->magic==0x56737450);
 f->dispatch(f,10,0,0,NULL,sr);f->dispatch(f,12,0,1,NULL,0);
 float left[256],right[256],*buf[]={left,right};
 for(int j=0;j<5;j++){
 float amp=(float[]){0,.03,.2,.95,2.5}[j];
 double a=0,b=0;float peak=0;
 for(int k=0;k<sr*2;k+=256){
 for(int i=0;i<256;i++){left[i]=amp*sinf((k+i)*6.2831853f*440/sr);right[i]=-.5f*left[i];if(k>sr)a+=left[i]*left[i];}
 f->replace(f,buf,buf,256);
 for(int i=0;i<256;i++){assert(isfinite(left[i])&&fabsf(left[i])<.89001f&&fabsf(right[i]+.5f*left[i])<.000001f);if(k>sr)b+=left[i]*left[i];peak=fmaxf(peak,fabsf(left[i]));}
 }
 if(j==0)assert(!peak);if(j==1)assert(b>2*a);
 if(sr==48000&&a)printf("Amplitude %.2f RMS change %.2f dB, output peak %.4f\n",amp,10*log10(b/a),peak);
 }
 f->dispatch(f,1,0,0,NULL,0);
 }
}
