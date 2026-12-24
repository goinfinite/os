package sharedHelper

import tkPresentation "github.com/goinfinite/tk/src/presentation"

func NewLiaisonResponse(
	status tkPresentation.LiaisonResponseStatus,
	body any,
	readableMessage string,
) tkPresentation.LiaisonResponse {
	return tkPresentation.LiaisonResponse{
		Status:          status,
		Body:            body,
		ReadableMessage: readableMessage,
	}
}

func NewLiaisonResponseNoMessage(
	status tkPresentation.LiaisonResponseStatus,
	body any,
) tkPresentation.LiaisonResponse {
	return NewLiaisonResponse(status, body, "")
}
