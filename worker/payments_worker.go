package worker

import (
	"log"
	"mobility-app/app/api"
	"mobility-app/service"
)

const workerCount = 200

func RunPaymentWorkers(queueSize chan api.PaymentNotificationRequest, paymentSrv *service.PaymentService) {
	for range workerCount {
		go worker(queueSize, paymentSrv)
	}
}

func worker(queueSize chan api.PaymentNotificationRequest, paymentSrc *service.PaymentService) {
	for pay := range queueSize {
		if err := paymentSrc.ProcessRepaymentRequest(pay); err != nil {
			log.Println("Payment  processing failed: transaction_reference: error:", pay.TransactionReference, err.Error())
		}
	}

}
