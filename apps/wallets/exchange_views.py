import logging

from rest_framework import status
from rest_framework.permissions import IsAuthenticated
from rest_framework.response import Response
from rest_framework.views import APIView

from .exchange_serializers import ExchangePreviewSerializer
from .go_client import (
    FinancialEngineClient,
    FinancialEngineError,
)

logger = logging.getLogger(__name__)


class ExchangePreviewView(APIView):
    permission_classes = [IsAuthenticated]

    def post(self, request):
        serializer = ExchangePreviewSerializer(data=request.data)

        if not serializer.is_valid():
            return Response(
                serializer.errors,
                status=status.HTTP_400_BAD_REQUEST,
            )

        data = serializer.validated_data

        try:
            client = FinancialEngineClient()

            result = client.preview_exchange(
                from_currency=data["from_currency"],
                to_currency=data["to_currency"],
                amount_minor=data["amount_minor"],
            )

            return Response(
                result,
                status=status.HTTP_200_OK,
            )

        except FinancialEngineError:
            logger.exception(
                "Exchange preview request failed for user %s",
                request.user.pk,
            )

            return Response(
                {
                    "detail": "Exchange preview is temporarily unavailable."
                },
                status=status.HTTP_503_SERVICE_UNAVAILABLE,
            )