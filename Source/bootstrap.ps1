$ErrorActionPreference='Stop'
$ProgressPreference='SilentlyContinue'
[Console]::OutputEncoding=[Text.Encoding]::UTF8
$eq=$env:WAVE_EQ_ROOT
$cfg=$env:WAVE_EQ_CFG
$engine=Join-Path $eq 'EqualizerAPO.dll'
function Ready { (Test-Path -LiteralPath $engine -PathType Leaf) -and (Test-Path -LiteralPath $cfg -PathType Leaf) }
function CheckHash($Path,$Expected) {
 if((Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash -ne $Expected){throw 'Package checksum mismatch. Installation stopped.'}
}
try {
 if(!(Ready)){
  if(Test-Path -LiteralPath $cfg -PathType Leaf){
   $saveDir=Join-Path $env:LOCALAPPDATA ('WaveAudio-Backup\'+[guid]::NewGuid().ToString('N'))
   $null=New-Item -Path $saveDir -ItemType Directory -Force
   $backup=Join-Path $saveDir 'config.txt'
   [IO.File]::Copy($cfg,$backup,$false)
   if((Get-FileHash -LiteralPath $backup).Hash -ne (Get-FileHash -LiteralPath $cfg).Hash){throw 'Backup failed. Repair stopped.'}
   "Saved existing config: $backup"
  }
  $tmp=Join-Path ([IO.Path]::GetTempPath()) ('WaveAudio-'+[guid]::NewGuid().ToString('N'))
  $null=New-Item -ItemType Directory -Path $tmp
  $file=Join-Path $tmp 'EqualizerAPO-x64-1.4.2.exe'
  try {
   [Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12
   $installerName='EqualizerAPO-x64-1.4.2.exe'
   $page='https://sourceforge.net/projects/equalizerapo/files/1.4.2/EqualizerAPO-x64-1.4.2.exe/download'
   function Confirm-WavePackage {
     $length=(Get-Item -LiteralPath $file).Length
     if($length -gt 30000000){throw 'Unexpected package size.'}
     $stream=[IO.File]::OpenRead($file)
     try {
       if($stream.ReadByte() -ne 77 -or $stream.ReadByte() -ne 90){throw "Received a non-EXE response ($length bytes)."}
     } finally {$stream.Dispose()}
     CheckHash $file '7403be7427bbe1936a40dded082829b6e217fc4f5990fee5cba501f0ae055afa'
   }
   $downloaded=$false
   $problem='No verified installer found.'
   $downloadDir=Join-Path $env:USERPROFILE 'Downloads'
   $candidates=@((Join-Path (Get-Location).Path $installerName))
   if(Test-Path -LiteralPath $downloadDir){
    $candidates+=@(Get-ChildItem -LiteralPath $downloadDir -File -Filter 'EqualizerAPO-x64-1.4.2*.exe' -ErrorAction SilentlyContinue | Where-Object {$_.Length -lt 30000000} | Sort-Object LastWriteTime -Descending | Select-Object -First 4 -ExpandProperty FullName)
   }
   foreach($candidate in $candidates){
    if(!(Test-Path -LiteralPath $candidate -PathType Leaf)){continue}
    try {
     [IO.File]::Copy($candidate,$file,$true)
     Confirm-WavePackage
     $downloaded=$true
     break
    }catch{$problem=$_.Exception.Message}
   }
   if(!$downloaded){
    foreach($server in @('downloads.sourceforge.net','netix.dl.sourceforge.net','pilotfiber.dl.sourceforge.net')){
     try{
      $url='https://'+$server+'/project/equalizerapo/1.4.2/'+$installerName
      Invoke-WebRequest -Uri $url -UseBasicParsing -OutFile $file -TimeoutSec 25
      Confirm-WavePackage
      $downloaded=$true
      break
     }catch{$problem=$_.Exception.Message}
    }
   }
   if(!$downloaded){
    Add-Type -AssemblyName System.Windows.Forms
    $answer=[Windows.Forms.MessageBox]::Show("No verified installer downloaded. $problem`n`nOpen SourceForge in your browser? Save $installerName to Downloads. Then select the finished file in the Thunder dialog. Thunder will verify it before launch.",'Thunder | Browser download','YesNo','Question')
    if($answer -ne [Windows.Forms.DialogResult]::Yes){throw $problem}
    Start-Process -FilePath $page
    $dialog=New-Object System.Windows.Forms.OpenFileDialog
    try {
     $dialog.Title='After downloading, select EqualizerAPO-x64-1.4.2.exe'
     $dialog.Filter='Equalizer APO x64 1.4.2|EqualizerAPO-x64-1.4.2*.exe|Applications|*.exe'
     $dialog.InitialDirectory=$downloadDir
     if($dialog.ShowDialog() -ne [Windows.Forms.DialogResult]::OK){throw 'Download later and reopen Thunder. Downloads will be checked.'}
     [IO.File]::Copy($dialog.FileName,$file,$true)
    } finally {$dialog.Dispose()}
   }
   Confirm-WavePackage
   $proc=Start-Process -FilePath $file -WorkingDirectory $tmp -Wait -PassThru
   if($proc.ExitCode -notin @(0,3010)){throw "Installer closed with code $($proc.ExitCode)."}
   if(!(Ready)){throw 'Installer closed. Recheck the detected paths above and restart if requested.'}
   'Equalizer APO installed. Select Realtek Speakers in Device Selector. Restart if requested.'
  } finally {
   if(Test-Path -LiteralPath $file){Remove-Item -LiteralPath $file -Force}
   if(!(Get-ChildItem -LiteralPath $tmp -Force)){Remove-Item -LiteralPath $tmp}
  }
 }
} catch { "Equalizer APO: $($_.Exception.Message) Use Thunder > ... > Download Equalizer APO for manual installation." }
