//go:build android

package hardware

/*
#cgo LDFLAGS: -lcamera2ndk

#include "jni.h"
#include "camera/NdkCameraWindowType.h"
#include "camera/NdkCaptureRequest.h"
#include "camera/NdkCameraError.h"
#include "camera/NdkCameraMetadataTags.h"
#include "camera/NdkCameraManager.h"
#include "camera/NdkCameraDevice.h"
#include "camera/NdkCaptureRequest.h"
#include "camera/NdkCameraCaptureSession.h"
#include "camera/NdkCameraMetadata.h"
#include <stdlib.h>
#include <stdio.h>

#if __ANDROID_API__<24
#error android api <24 error
#endif

int ACAMERA_CONTROL_CAPTURE_INTENT1=(1<<16)+13;


typedef void (*ACameraDevice_StateCallback)(void* context, struct ACameraDevice* device);
typedef void (*ACameraDevice_ErrorStateCallback)(void* context, struct ACameraDevice* device, int error);






struct ACameraManager *camgr=NULL;
struct ACameraIdList *camls=NULL;
struct ACameraDevice *cadev=NULL;
struct ACaptureRequest *capreq=NULL;
struct ACaptureSessionOutputContainer *casectn=NULL;
struct ACameraCaptureSession *capsec=NULL;
int firstreq=1;
const struct ACameraMetadata *cametarl=NULL;

void ACameraCaptureSession_stateCallback1(void* context, struct ACameraCaptureSession *session) {
	fprintf(stdout,"ACameraCaptureSession_stateCallback1 %s[%d]\n",__FILE__,__LINE__);
}
void ACameraCaptureSession_stateCallback2(void* context, struct ACameraCaptureSession *session) {
	fprintf(stdout,"ACameraCaptureSession_stateCallback2 %s[%d]\n",__FILE__,__LINE__);
}
void ACameraCaptureSession_stateCallback3(void* context, struct ACameraCaptureSession *session) {
	fprintf(stdout,"ACameraCaptureSession_stateCallback3 %s[%d]\n",__FILE__,__LINE__);
}
void ACameraCaptureSession_captureCallback_start1(void* context,struct ACameraCaptureSession* session,const struct ACaptureRequest* request, int64_t timestamp){
	fprintf(stdout,"ACameraCaptureSession_captureCallback_start1 %s[%d]\n",__FILE__,__LINE__);
}
void ACameraCaptureSession_captureCallback_result1(void* context, struct ACameraCaptureSession* session,struct ACaptureRequest* request, const struct ACameraMetadata* result){
	fprintf(stdout,"ACameraCaptureSession_captureCallback_result1 %s[%d]\n",__FILE__,__LINE__);
}
void ACameraCaptureSession_captureCallback_result2(void* context, struct ACameraCaptureSession* session,struct ACaptureRequest* request, const struct ACameraMetadata* result){
	fprintf(stdout,"ACameraCaptureSession_captureCallback_result2 %s[%d]\n",__FILE__,__LINE__);
	cametarl=result;
}
void ACameraCaptureSession_captureCallback_failed1(void* context, struct ACameraCaptureSession* session,struct ACaptureRequest* request, struct ACameraCaptureFailure* failure){
	fprintf(stdout,"ACameraCaptureSession_captureCallback_failed1 %s[%d]\n",__FILE__,__LINE__);
}
void ACameraCaptureSession_captureCallback_sequenceEnd1(void* context, struct ACameraCaptureSession* session,int sequenceId, int64_t frameNumber){
	fprintf(stdout,"ACameraCaptureSession_captureCallback_sequenceEnd1 %s[%d]\n",__FILE__,__LINE__);
}
void ACameraCaptureSession_captureCallback_sequenceAbort1(void* context, struct ACameraCaptureSession* session,int sequenceId){
	fprintf(stdout,"ACameraCaptureSession_captureCallback_sequenceAbort1 %s[%d]\n",__FILE__,__LINE__);
}
void ACameraCaptureSession_captureCallback_bufferLost1(void* context, struct ACameraCaptureSession* session,struct ACaptureRequest* request, struct ANativeWindow* window, int64_t frameNumber){
	fprintf(stdout,"ACameraCaptureSession_captureCallback_bufferLost1 %s[%d]\n",__FILE__,__LINE__);
}

static char* initCamera() {
	int getcarl=-1;
	struct ACaptureRequest *camreq=NULL;
	int TEMPLATE_STILL_CAPTURE1=2;
	int camreqrl=-1;
	ACameraDevice_StateCallbacks cmdevcb;
	ACameraCaptureSession_stateCallbacks caseccb;
	int capcrerl=-1;
	int caopenrl=-1;
	//struct ACameraManager* camgr=NULL;
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	camgr=ACameraManager_create();
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	fprintf(stdout,"after ACameraManager_create %s[%d]\n",__FILE__,__LINE__);
	//struct ACameraIdList *camls=NULL;
	getcarl=ACameraManager_getCameraIdList(camgr,&camls);
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	fprintf(stdout,"after ACameraManager_getCameraIdList %s[%d]\n",__FILE__,__LINE__);
	if(getcarl!=0){
		fprintf(stdout,"after ACameraManager_getCameraIdList %d %s[%d]\n",__FILE__,__LINE__,getcarl);
		return "ACameraManager_getCameraIdList error";
	}
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	cmdevcb.context=NULL;
	cmdevcb.onDisconnected=NULL;
	cmdevcb.onError=NULL;
	//struct ACameraDevice *cadev=NULL;
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	caopenrl=ACameraManager_openCamera(camgr, camls->cameraIds[0], &cmdevcb, &cadev);
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	if(caopenrl!=0){
		fprintf(stdout,"after ACameraManager_getCameraIdList %d %s[%d]\n",__FILE__,__LINE__,caopenrl);
		return "ACameraManager_openCamera error";
	}
	fprintf(stdout,"after ACameraManager_openCamera %s[%d]\n",__FILE__,__LINE__);
	camreqrl=ACameraDevice_createCaptureRequest(cadev, TEMPLATE_STILL_CAPTURE1, &camreq);
	fprintf(stdout,"after ACameraDevice_createCaptureRequest %s[%d]\n",__FILE__,__LINE__);
	if(camreqrl!=0){
		fprintf(stdout,"after ACameraManager_getCameraIdList %d %s[%d]\n",__FILE__,__LINE__,camreqrl);
		return "ACameraDevice_createCaptureRequest error";
	}
	//struct ACaptureSessionOutputContainer *casectn=NULL;
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	ACaptureSessionOutputContainer_create(&casectn);
	fprintf(stdout,"after ACaptureSessionOutputContainer_create %s[%d]\n",__FILE__,__LINE__);
	caseccb.context=NULL;
	caseccb.onClosed=ACameraCaptureSession_stateCallback1;
	caseccb.onReady=ACameraCaptureSession_stateCallback2;
	caseccb.onActive=ACameraCaptureSession_stateCallback3;
	//struct ACameraCaptureSession *capsec=NULL;
	capcrerl=ACameraDevice_createCaptureSession(cadev,casectn,&caseccb,&capsec);
	fprintf(stdout,"after ACameraDevice_createCaptureSession %s[%d]\n",__FILE__,__LINE__);
	//struct ACaptureRequest *capreq=NULL;
	capreq=camreq;
	//struct ACameraCaptureSession_captureCallbacks capcb;
	//capcb.context=NULL;
	//capcb.ACameraCaptureSession_captureCallback_start=ACameraCaptureSession_captureCallback_start1;
	//capcb.onCaptureProgressed=ACameraCaptureSession_captureCallback_result1;
	//capcb.onCaptureCompleted=ACameraCaptureSession_captureCallback_result2;
	//capcb.onCaptureFailed=ACameraCaptureSession_captureCallback_failed1;
	//capcb.onCaptureSequenceCompleted=ACameraCaptureSession_captureCallback_sequenceEnd1;
	//capcb.onCaptureSequenceAborted=ACameraCaptureSession_captureCallback_sequenceAbort1;
	//capcb.onCaptureBufferLost=ACameraCaptureSession_captureCallback_bufferLost1;
	//if(firstreq==1){
	//	firstreq=0;
	//	int captureSequenceId;
	//	int numRequests=1;
	//	camera_status_t caprl=ACameraCaptureSession_capture(capsec, &capcb, numRequests, &capreq, &captureSequenceId);
	//	fprintf(stdout,"captureSequenceId %d %s[%d]\n",__FILE__,__LINE__,captureSequenceId);
	//	ACameraMetadata_const_entry cameta;
	//	camera_status_t ACameraMetadata_getConstEntry(cametarl,ACAMERA_CONTROL_CAPTURE_INTENT1, &cameta);
	//	fprintf("ACameraMetadata_const_entry tag:%d type:%d count:%d data:%p %s[%d]\n",__FILE__,__LINE__, cameta.tag, cameta.type, cameta.count, cameta.data);
	//	//ACameraMetadata_free(ACameraMetadata* metadata);
	//}else{
	//	int captureSequenceId;
	//	int numRequests=1;
	//	camera_status_t caprl=ACameraCaptureSession_setRepeatingRequest(capsec, &capcb, numRequests, &capreq, &captureSequenceId);
	//	fprintf(stdout,"captureSequenceId %d %s[%d]\n",__FILE__,__LINE__,captureSequenceId);
	//	ACameraMetadata_const_entry cameta;
	//	camera_status_t ACameraMetadata_getConstEntry(cametarl,ACAMERA_CONTROL_CAPTURE_INTENT1, &cameta);
	//	fprintf("ACameraMetadata_const_entry tag:%d type:%d count:%d data:%p %s[%d]\n",__FILE__,__LINE__, cameta.tag, cameta.type, cameta.count, cameta.data);
	//	//ACameraMetadata_free(ACameraMetadata* metadata);
	//}

    //int ACameraCaptureSession_stopRepeating(capsec);

	//int ACameraCaptureSession_abortCaptures(capsec);

	//ACaptureSessionOutputContainer_free(&casectn);

	//ACaptureRequest_free(capreq);

	//ACameraDevice_close(cadev);

	//ACameraManager_deleteCameraIdList(camls);

	//ACameraManager_delete(camgr);

	return NULL;
}


static char* cameraGetPicture(void *pic) {
	int captureSequenceId;
	int numRequests=1;
	int caprl=-1;
	ACameraMetadata_const_entry *cameta=NULL;
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	struct ACameraCaptureSession_captureCallbacks capcb;
	capcb.context=NULL;
	capcb.onCaptureStarted=ACameraCaptureSession_captureCallback_start1;
	capcb.onCaptureProgressed=ACameraCaptureSession_captureCallback_result1;
	capcb.onCaptureCompleted=ACameraCaptureSession_captureCallback_result2;
	capcb.onCaptureFailed=ACameraCaptureSession_captureCallback_failed1;
	capcb.onCaptureSequenceCompleted=ACameraCaptureSession_captureCallback_sequenceEnd1;
	capcb.onCaptureSequenceAborted=ACameraCaptureSession_captureCallback_sequenceAbort1;
	capcb.onCaptureBufferLost=ACameraCaptureSession_captureCallback_bufferLost1;
	fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
	if(firstreq==1){
		fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
		firstreq=0;
		caprl=ACameraCaptureSession_capture(capsec, &capcb, numRequests, &capreq, &captureSequenceId);
		fprintf(stdout,"after ACameraCaptureSession_capture %s[%d]\n",__FILE__,__LINE__);
		fprintf(stdout,"captureSequenceId %d %s[%d]\n",__FILE__,__LINE__,captureSequenceId);
		int geenrl=ACameraMetadata_getConstEntry(cametarl,ACAMERA_CONTROL_CAPTURE_INTENT1, cameta);
		fprintf(stdout,"after ACameraMetadata_getConstEntry %s[%d]\n",__FILE__,__LINE__);
		//fprintf("ACameraMetadata_const_entry tag:%d type:%d count:%d data:%p %s[%d]\n", cameta->tag, cameta->type, cameta->count, cameta->data, __FILE__,__LINE__);
		//ACameraMetadata_free(ACameraMetadata* metadata);
	}else{
		fprintf(stdout,"after cameraGetPicture %s[%d]\n",__FILE__,__LINE__);
		caprl=ACameraCaptureSession_setRepeatingRequest(capsec, &capcb, numRequests, &capreq, &captureSequenceId);
		fprintf(stdout,"after ACameraCaptureSession_setRepeatingRequest %s[%d]\n",__FILE__,__LINE__);
		fprintf(stdout,"captureSequenceId %d %s[%d]\n",__FILE__,__LINE__,captureSequenceId);
		int geenrl=ACameraMetadata_getConstEntry(cametarl,ACAMERA_CONTROL_CAPTURE_INTENT1, cameta);
		fprintf(stdout,"after ACameraMetadata_getConstEntry %s[%d]\n",__FILE__,__LINE__);
		//fprintf("ACameraMetadata_const_entry tag:%d type:%d count:%d data:%p %s[%d]\n", cameta->tag, cameta->type, cameta->count, cameta->data,__FILE__,__LINE__);
		//ACameraMetadata_free(ACameraMetadata* metadata);
	}
    return NULL;
}

static char* releaseCamera() {
	fprintf(stdout,"after releaseCamera %s[%d]\n",__FILE__,__LINE__);
    int stopreprl=ACameraCaptureSession_stopRepeating(capsec);
	fprintf(stdout,"after ACameraCaptureSession_stopRepeating %s[%d]\n",__FILE__,__LINE__);
	int abortcaprl=ACameraCaptureSession_abortCaptures(capsec);
	fprintf(stdout,"after ACameraCaptureSession_abortCaptures %s[%d]\n",__FILE__,__LINE__);
	ACameraCaptureSession_close(capsec);
	fprintf(stdout,"after ACameraCaptureSession_abortCaptures  %s[%d]\n",__FILE__,__LINE__);
	ACaptureSessionOutputContainer_free(&casectn);
	fprintf(stdout,"after ACaptureSessionOutputContainer_free %s[%d]\n",__FILE__,__LINE__);
	ACaptureRequest_free(capreq);
	fprintf(stdout,"after ACaptureRequest_free %s[%d]\n",__FILE__,__LINE__);
	ACameraDevice_close(cadev);
	fprintf(stdout,"after ACameraDevice_close %s[%d]\n",__FILE__,__LINE__);
	ACameraManager_deleteCameraIdList(camls);
	fprintf(stdout,"after ACameraManager_deleteCameraIdList %s[%d]\n",__FILE__,__LINE__);
	ACameraManager_delete(camgr);
	fprintf(stdout,"after ACameraManager_delete %s[%d]\n",__FILE__,__LINE__);
	return NULL;
}

*/
import "C"

import (
	"errors"
	"log"
	"unsafe"
)

var (
	careq *Camera
)

func cameraOpenOSOverride() error {
	dpr("camera start open")
	msg:=C.initCamera()
	dpr("camera open result msg",msg)
	if msg==nil {
		return nil
	}else{
		log.P(C.GoString(msg))
		return errors.New(C.GoString(msg))
	}
}

func cameraCloseOSOverride() error {
	msg:=C.releaseCamera()
	if msg==nil {
		return nil
	}else{
		log.P(C.GoString(msg))
		return errors.New(C.GoString(msg))
	}
}

func cameraNamesOSOverride() (ids []string) {
	ids=append(ids, "default")
	return ids
}

func cameraGetPictureOSOverride(id string, pic *[]byte) bool {
	msg:=C.cameraGetPicture(unsafe.Pointer(&(*pic)[0]))
	if msg==nil {
		return false
	}else{
		log.P(C.GoString(msg))
		return true
	}
}
