// Offline companion for the same processor. PCM little-endian stereo output.
// Builds for Windows with UTF-16 paths, and for POSIX with ordinary argv.
#include "thunder.h"
#include <stdio.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <math.h>
#ifdef _WIN32
#include <windows.h>
#include <io.h>
#include <fcntl.h>
#include <wchar.h>
typedef wchar_t Ch;
#define S(x) L##x
#define ENTRY wmain
#define LENGTH wcslen
#define CMP wcscmp
#define READ(path) _wfopen(path,L"rb")
#define REMOVE _wremove
static FILE *newfile(Ch *p){
 int fd=_wopen(p,_O_BINARY|_O_WRONLY|_O_CREAT|_O_EXCL,0600);
 if(fd<0)return NULL;
 FILE*f=_fdopen(fd,"wb");if(!f){_close(fd);REMOVE(p);}return f;
}
#else
typedef char Ch;
#define S(x) x
#define ENTRY main
#define LENGTH strlen
#define CMP strcmp
#define READ(path) fopen(path,"rb")
#define REMOVE remove
static FILE*newfile(Ch *p){return fopen(p,"wbx");}
#endif
static uint32_t get(const unsigned char*p,int n){
 uint32_t x=0;for(int j=0;j<n;j++)x|=(uint32_t)p[j]<<(8*j);return x;
}
static void put(unsigned char*p,uint32_t x,int n){for(int j=0;j<n;j++)p[j]=x>>(8*j);}
static float decode(const unsigned char*p,int bytes){
 double scale=(double)((uint32_t)1<<(8*bytes-1)),v=get(p,bytes);
 return (float)((v>=scale?v-2*scale:v)/scale);
}
typedef struct {int bytes,ch,rate;uint32_t frames;} Format;
static int parse(FILE*f,Format *fmt){
 unsigned char h[40];if(fread(h,1,12,f)!=12||memcmp(h,"RIFF",4)||memcmp(h+8,"WAVE",4))return 0;
 int valid=0;
 for(int j=0;j<1000;j++){
  if(fread(h,1,8,f)!=8)return 0;
  uint32_t n=get(h+4,4);
  if(!memcmp(h,"data",4)){
   if(!valid||!n||n%(fmt->ch*fmt->bytes))return 0;
   fmt->frames=n/(fmt->ch*fmt->bytes);
   return fmt->frames<(UINT32_MAX-36)/6;
  }
  if(n>16777216)return 0;
  if(!memcmp(h,"fmt ",4)){
   if(n<16||fread(h,1,16,f)!=16)return 0;
   int bits=get(h+14,2);
   fmt->rate=(int)get(h+4,4);fmt->bytes=bits/8;fmt->ch=get(h+2,2);
   if(get(h,2)!=1||(bits!=16&&bits!=24&&bits!=32)||fmt->ch<1||fmt->ch>2||
      fmt->rate<8000||fmt->rate>384000||get(h+12,2)!=(unsigned)(fmt->bytes*fmt->ch))return 0;
   valid=1;n-=16;
  }
  if(fseek(f,n+(n&1),SEEK_CUR))return 0;
 }
 return 0;
}
static inline float clamp1(float x){return x<-1.f?-1.f:(x>1.f?1.f:x);}
static int render(FILE*in,FILE*out,Format fmt,Thunder *s){
 unsigned char hdr[44]="RIFF....WAVEfmt ....\001\000\002";
 put(hdr+4,36+6*fmt.frames,4);put(hdr+16,16,4);
 put(hdr+24,fmt.rate,4);put(hdr+28,6*fmt.rate,4);put(hdr+32,6,2);put(hdr+34,24,2);
 memcpy(hdr+36,"data",4);put(hdr+40,6*fmt.frames,4);
 if(fwrite(hdr,1,44,out)!=44)return 0;
 unsigned char data[32768];float l[4096],r[4096];
 uint32_t delay=thunder_latency(s),stride=fmt.ch*fmt.bytes;
 for(uint32_t pos=0;pos<fmt.frames+delay;){
  uint32_t count=fmt.frames+delay-pos;if(count>4096)count=4096;
  uint32_t take=pos<fmt.frames?fmt.frames-pos:0;if(take>count)take=count;
  if(take&&fread(data,stride,take,in)!=take)return 0;
  for(uint32_t j=0;j<count;j++){
   l[j]=j<take?decode(data+stride*j,fmt.bytes):0;
   r[j]=j<take?decode(data+stride*j+(fmt.ch-1)*fmt.bytes,fmt.bytes):0;
  }
  thunder_process(s,l,r,l,r,count,0);
  size_t bytes=0;
  for(uint32_t j=0;j<count;j++)if(pos+j>=delay){
   put(data+bytes,(uint32_t)lroundf(clamp1(l[j])*8388607.f),3);
   put(data+bytes+3,(uint32_t)lroundf(clamp1(r[j])*8388607.f),3);bytes+=6;
  }
  if(fwrite(data,1,bytes,out)!=bytes)return 0;
  pos+=count;
 }
 return 1;
}
static int work(int argc,Ch**argv){
 const Ch*names[]={S("game"),S("movie"),S("music"),S("voice"),S("auto"),S("iem")};
 if(argc<2||argc>3){puts("Drop a WAV onto ThunderRender.exe, or run ThunderRender.exe input.wav auto");return 1;}
 int mode=0;
 if(argc==3){
  while(mode<T_COUNT&&CMP(argv[2],names[mode]))mode++;
  if(mode==T_COUNT){puts("Choose game, movie, music, voice, auto or iem.");return 1;}
 }else{
  puts("Thunder | Offline render\n1  Game     2  Movie     3  Music     4  Voice     5  Auto     6  IEM\nChoose 1-6 and press Enter.");
  char line[48];if(!fgets(line,sizeof line,stdin)||line[0]<'1'||line[0]>'6')return 1;mode=line[0]-'1';
 }
 FILE*in=READ(argv[1]);if(!in){puts("Cannot read the input file.");return 1;}
 Format fmt={0};
 if(!parse(in,&fmt)){puts("Use a mono or stereo PCM WAV (16, 24 or 32-bit integer).");fclose(in);return 1;}
 Thunder*s=thunder_create(fmt.rate,mode);
 size_t len=LENGTH(argv[1]);Ch*path=calloc(len+40,sizeof(Ch));
 if(!path||!s){free(path);thunder_free(s);fclose(in);return 1;}
 memcpy(path,argv[1],len*sizeof(Ch));
 const Ch *piece[]={S(".Thunder-"),names[mode],S(".wav")};
 for(int i=0;i<3;i++){size_t n=LENGTH(piece[i]);memcpy(path+len,piece[i],n*sizeof(Ch));len+=n;}
 FILE*out=newfile(path);int ok=0;
 if(!out)puts("Cannot create the output. Check write access or move the previous render.");
 else{
  ok=render(in,out,fmt,s);if(fclose(out))ok=0;
  if(!ok){REMOVE(path);puts("Incomplete input or write error. Render cancelled.");}
  else printf("Saved %u frames beside the original, with .Thunder-<mode>.wav appended.\n",fmt.frames);
 }
 fclose(in);thunder_free(s);free(path);return !ok;
}
int ENTRY(int argc,Ch**argv){
 int rc=work(argc,argv);
#ifdef _WIN32
 if(argc<3){puts("Press Enter to close.");getchar();}
#endif
 return rc;
}
