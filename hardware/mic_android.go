//go:build android
package hardware


/*

#include <jni.h>
#include <stdlib.h>
#include <stdio.h>

static jclass android_media_AudioFormat;
static jclass android_media_AudioManager;
static jclass android_media_AudioRecord;

static char* initAudioRecord(uintptr_t java_vm, uintptr_t jni_env,
    int sampleRate, int channelNum, int bitDepthInBytes, jobject* audioRecord, int bufferSize) {
  JavaVM* vm = (JavaVM*)java_vm;
  JNIEnv* env = (JNIEnv*)jni_env;
  fprintf(stderr,"core micc 1\n");
  jclass local = (*env)->FindClass(env, "android/media/AudioFormat");
  android_media_AudioFormat = (*env)->NewGlobalRef(env, local);
  (*env)->DeleteLocalRef(env, local);
	fprintf(stderr,"core micc 2\n");
  local = (*env)->FindClass(env, "android/media/AudioManager");
  android_media_AudioManager = (*env)->NewGlobalRef(env, local);
  (*env)->DeleteLocalRef(env, local);
fprintf(stderr,"core micc 3\n");
  local = (*env)->FindClass(env, "android/media/AudioRecord");
  android_media_AudioRecord = (*env)->NewGlobalRef(env, local);
  (*env)->DeleteLocalRef(env, local);
fprintf(stderr,"core micc 4\n");
  const jint android_media_AudioFormat_CHANNEL_OUT_MONO =
      (*env)->GetStaticIntField(
          env, android_media_AudioFormat,
          (*env)->GetStaticFieldID(env, android_media_AudioFormat, "CHANNEL_IN_MONO", "I"));
		  fprintf(stderr,"core micc 5\n");
  const jint android_media_AudioFormat_CHANNEL_OUT_STEREO =
      (*env)->GetStaticIntField(
          env, android_media_AudioFormat,
          (*env)->GetStaticFieldID(env, android_media_AudioFormat, "CHANNEL_IN_STEREO", "I"));
		  fprintf(stderr,"core micc 6\n");
  const jint android_media_AudioFormat_ENCODING_PCM_8BIT =
      (*env)->GetStaticIntField(
          env, android_media_AudioFormat,
          (*env)->GetStaticFieldID(env, android_media_AudioFormat, "ENCODING_PCM_8BIT", "I"));
		  fprintf(stderr,"core micc 7\n");
  const jint android_media_AudioFormat_ENCODING_PCM_16BIT =
      (*env)->GetStaticIntField(
          env, android_media_AudioFormat,
          (*env)->GetStaticFieldID(env, android_media_AudioFormat, "ENCODING_PCM_16BIT", "I"));
			fprintf(stderr,"core micc 8\n");
  jint channel = android_media_AudioFormat_CHANNEL_OUT_MONO;
  switch (channelNum) {
  case 1:
    channel = android_media_AudioFormat_CHANNEL_OUT_MONO;
    break;
  case 2:
    channel = android_media_AudioFormat_CHANNEL_OUT_STEREO;
    break;
  default:
    return "invalid channel";
  }
	fprintf(stderr,"core micc 9\n");
  jint encoding = android_media_AudioFormat_ENCODING_PCM_8BIT;
  switch (bitDepthInBytes) {
  case 1:
    encoding = android_media_AudioFormat_ENCODING_PCM_8BIT;
    break;
  case 2:
    encoding = android_media_AudioFormat_ENCODING_PCM_16BIT;
    break;
  default:
    return "invalid bitDepthInBytes";
  }
	fprintf(stderr,"core micc 10 %d %d %d %d\n",sampleRate, channel, encoding, bufferSize);
  const jobject tmpAudioRecord =
      (*env)->NewObject(
          env, android_media_AudioRecord,
          (*env)->GetMethodID(env, android_media_AudioRecord, "<init>", "(IIIII)V"),
          1,sampleRate, channel, encoding, bufferSize);
		  fprintf(stderr,"core micc 11\n");
  *audioRecord = (*env)->NewGlobalRef(env, tmpAudioRecord);
  (*env)->DeleteLocalRef(env, tmpAudioRecord);
	fprintf(stderr,"core micc 12 %p %p %p\n",*audioRecord,android_media_AudioRecord, *env);
  (*env)->CallVoidMethod(env, *audioRecord,(*env)->GetMethodID(env, android_media_AudioRecord, "startRecording", "()V"));
		fprintf(stderr,"core micc 13\n");
  return NULL;
}

static char* readToAudioRecord(uintptr_t java_vm, uintptr_t jni_env,
    jobject audioRecord, int bitDepthInBytes, void* data, int length) {
  JavaVM* vm = (JavaVM*)java_vm;
  JNIEnv* env = (JNIEnv*)jni_env;

  //(*env)->CallVoidMethod(env, audioRecord,(*env)->GetMethodID(env, android_media_AudioRecord, "startRecording", "()V"));
  //fprintf(stderr,"core micc 100\n");

  jbyteArray arrInBytes;
  jshortArray arrInShorts;
  switch (bitDepthInBytes) {
  case 1:
    arrInBytes = (*env)->NewByteArray(env, length);
    //(*env)->SetByteArrayRegion(env, arrInBytes, 0, length, data);
    fprintf(stderr,"core micc 108\n");
    break;
  case 2:
    arrInShorts = (*env)->NewShortArray(env, length);
    //(*env)->SetShortArrayRegion(env, arrInShorts, 0, length, data);
    fprintf(stderr,"core micc 113\n");
    break;
  }

  jint result;
  static jmethodID read1 = NULL;
  static jmethodID read2 = NULL;
  if (!read1) {
    read1 = (*env)->GetMethodID(env, android_media_AudioRecord, "read", "([BII)I");
	fprintf(stderr,"core micc 122\n");
  }
  if (!read2) {
    read2 = (*env)->GetMethodID(env, android_media_AudioRecord, "read", "([SII)I");
	fprintf(stderr,"core micc 126\n");
  }
  switch (bitDepthInBytes) {
  case 1:
    result = (*env)->CallIntMethod(env, audioRecord, read1, arrInBytes, 0, length);
	fprintf(stderr,"core micc 131\n");
    //(*env)->DeleteLocalRef(env, arrInBytes);
	fprintf(stderr,"core micc 133\n");
    break;
  case 2:
    result = (*env)->CallIntMethod(env, audioRecord, read2, arrInShorts, 0, length);
	fprintf(stderr,"core micc 137\n");
    //(*env)->DeleteLocalRef(env, arrInShorts);
	fprintf(stderr,"core micc 139\n");
    break;
  }
	fprintf(stderr,"core micc 142 %d\n", result);
  switch (result) {
  case -3: // ERROR_INVALID_OPERATION
    return "invalid operation";
  case -2: // ERROR_BAD_VALUE
    return "bad value";
  case -1: // ERROR
    return "error";
  }
  if (result < 0) {
	fprintf(stderr,"coremicc 152\n");
    return "unknown error";
  }
  fprintf(stderr,"core micc 155\n");
  
  
  switch (bitDepthInBytes) {
  case 1:{
	fprintf(stderr,"core micc 156\n");
	long len = (*env)->GetArrayLength(env, arrInBytes);//获取源数组长度
	fprintf(stderr,"core micc 157 %d\n",len);
	(*env)->GetByteArrayRegion(env, arrInBytes, 0, len, (jbyte *)data);//赋值到cs
	(*env)->DeleteLocalRef(env, arrInBytes);//删除引用
	fprintf(stderr,"core micc 161\n");
    break;
  }
  case 2:{
	fprintf(stderr,"core micc 165\n");
	long len = (*env)->GetArrayLength(env, arrInShorts);//获取源数组长度
	fprintf(stderr,"core micc 167 %d\n",len);
	(*env)->GetShortArrayRegion(env, arrInShorts, 0, len, (jshort *)data);//赋值到cs
	(*env)->DeleteLocalRef(env, arrInShorts);//删除引用
	fprintf(stderr,"core micc 170\n");
    break;
  }
  }

  //(*env)->CallVoidMethod(env, audioRecord,(*env)->GetMethodID(env, android_media_AudioRecord, "stop", "()V"));
  fprintf(stderr,"core micc 159\n");
  return NULL;
}

static char* releaseAudioRecord(uintptr_t java_vm, uintptr_t jni_env,
    jobject audioRecord) {
  JavaVM* vm = (JavaVM*)java_vm;
  JNIEnv* env = (JNIEnv*)jni_env;

  (*env)->CallVoidMethod(
      env, audioRecord,
      (*env)->GetMethodID(env, android_media_AudioRecord, "release", "()V"));
  return NULL;
}

*/
import "C"



import (
	"log"
	"errors"
	"runtime"
	"unsafe"
	"cogentcore.org/core/system/driver/android"
)
type micDriver struct {
	sampleRate      int
	channelNum      int
	bitDepthInBytes int
	audioRecord     C.jobject
	chErr           chan error
	chBuffer        chan []byte
	tmp             []byte
	bufferSize      int
}


var (
	pmic *micDriver
	bufferSizeInBytes int
)

func micOpenOSOverride() error {
	var sampleRate,channelNum,bitDepthInBytes int=44100,1,2
	bufferSizeInBytes=44100
	pmic = &micDriver{
		sampleRate:      sampleRate,
		channelNum:      channelNum,
		bitDepthInBytes: bitDepthInBytes,
		chErr:           make(chan error),
		chBuffer:        make(chan []byte),
	}
	//runtime.SetFinalizer(pmic, (*driver).Close)
	log.Println("core micpos 1")
	if err := android.RunOnJVM(func(vm, env, ctx uintptr) error {
		audioRecord := C.jobject(0)
		if false {
			ppr("pos","1")
		}
		log.Println("core micpos 2")
		bufferSize := C.int(bufferSizeInBytes)
		if msg := C.initAudioRecord(C.uintptr_t(vm), C.uintptr_t(env),
			C.int(sampleRate), C.int(channelNum), C.int(bitDepthInBytes),
			&audioRecord, bufferSize); msg != nil {
			return errors.New("oto: initAutioRecord failed: " + C.GoString(msg))
		}
		log.Println("core micpos 3")
		if false {
			ppr("pos","2")
		}
		log.Println("core micpos 4")
		pmic.audioRecord = audioRecord
		pmic.bufferSize = int(bufferSize)
		return nil
	}); err != nil {
		log.Println("core micpos 5")
		if false {
			ppr("pos","3")
		}
		log.Println(err)
		return err
	}
	if false {
		ppr("pos","4")
	}
	log.Println("core micpos 6")
	return nil
}

func micCloseOSOverride() error {
	if pmic.audioRecord == 0 {
		return nil
	}
	log.Println("core micpos 237")
	runtime.SetFinalizer(pmic, nil)
	err := android.RunOnJVM(func(vm, env, ctx uintptr) error {
		if msg := C.releaseAudioRecord(C.uintptr_t(vm), C.uintptr_t(env),
			pmic.audioRecord); msg != nil {
			return errors.New("oto: release failed: " + C.GoString(msg))
		}
		log.Println("core micpos 244")
		return nil
	})
	log.Println("core micpos 247")
	pmic.audioRecord = 0
	return err
}

func micNamesOSOverride() (ids []string) {
	ids=append(ids, "default")
	return ids
}

func micRecordPCMOSOverride(id string, pcm *[]int16) bool {
	log.Println("core micpos 257")
	if err := android.RunOnJVM(func(vm, env, ctx uintptr) error {
		msg := (*C.char)(nil)
		log.Println("core micpos 260")
		switch pmic.bitDepthInBytes {
		case 1:
			msg = C.readToAudioRecord(C.uintptr_t(vm), C.uintptr_t(env),
				pmic.audioRecord, C.int(pmic.bitDepthInBytes),
				unsafe.Pointer(&(*pcm)[0]), C.int(bufferSizeInBytes))
			log.Println("core micpos 266")
		case 2:
			msg = C.readToAudioRecord(C.uintptr_t(vm), C.uintptr_t(env),
				pmic.audioRecord, C.int(pmic.bitDepthInBytes),
				unsafe.Pointer(&(*pcm)[0]), C.int(bufferSizeInBytes))
			log.Println("core micpos 271")
		default:
			panic("not reach")
		}
		if msg != nil {
			log.Println("core mic 290 error msg:",msg)
			//return errors.New("oto: loop failed: " + C.GoString(msg))
		}
		log.Println("core micpos 279")
		return nil
	}); err != nil {
		log.Println("core mic 282",err)
		//pmic.chErr <- err
		return false
	}
	log.Println("core micpos 286")
	
	return true
}
