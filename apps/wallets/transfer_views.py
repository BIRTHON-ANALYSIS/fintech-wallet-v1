
import logging

from rest_framework import status
from rest_framework.permissions import IsAuthenticated
from rest_framework.response import Response
from rest_framework.views import APIView

from .transfer_serializers import WalletTransferSerializer
from .services import transfer_between_wallets
from .go_client import FinancialEngineError


logger = logging.getLogger(__name__)


class WalletTransferView(APIView):
    permission_classes = [IsAuthenticated]

    def post(self, request):
        serializer = WalletTransferSerializer(data=request.data)

        if not serializer.is_valid():
            return Response(
                serializer.errors,
                status=status.HTTP_400_BAD_REQUEST,
            )

        data = serializer.validated_data

        idempotency_key = request.headers.get("Idempotency-Key")

        if not idempotency_key:
            return Response(
                {"detail": "Idempotency-Key header is required."},
                status=status.HTTP_400_BAD_REQUEST,
            )

        try:
            result = transfer_between_wallets(
                user=request.user,
                recipient_user_id=data["recipient_user_id"],
                amount_minor=data["amount_minor"],
                currency=data["currency"],
                idempotency_key=idempotency_key,
                description=data.get("description", ""),
            )

            return Response(
                {
                    "message": "Transfer completed successfully.",
                    "transaction": result,
                },
                status=status.HTTP_200_OK,
            )

        except FinancialEngineError as exc:
            logger.warning(
                "Transfer request failed for user %s: %s",
                request.user.pk,
                exc,
            )

            if exc.status_code == 409:
                return Response(
                    {"detail": "This idempotency key conflicts with an earlier request."},
                    status=status.HTTP_409_CONFLICT,
                )

            if exc.status_code == 422:
                return Response(
                    {"detail": "The transfer could not be completed. Check the wallet balance and status."},
                    status=status.HTTP_422_UNPROCESSABLE_ENTITY,
                )

            if exc.status_code == 400:
                return Response(
                    {"detail": "The transfer request was rejected."},
                    status=status.HTTP_400_BAD_REQUEST,
                )

            return Response(
                {"detail": "The financial service is temporarily unavailable. Retry using the same idempotency key."},
                status=status.HTTP_503_SERVICE_UNAVAILABLE,
            )

        except Exception:
            logger.exception(
                "Unexpected transfer error for user %s",
                request.user.pk,
            )

            return Response(
                {"detail": "An unexpected error occurred."},
                status=status.HTTP_500_INTERNAL_SERVER_ERROR,
            )
