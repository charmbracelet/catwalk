module Ui.Icon exposing
    ( Icon(..)
    , view
    , viewSize
    )

{-| The house icon set. Every glyph is an inline SVG stroked or filled
with `currentColor`, so it picks up the surrounding text color and
tracks component states (hover, selected, severity) without props.

`view` renders an icon at its natural size; `viewSize` renders it at
an explicit pixel size. Brand marks are assets, not icons: they live in
`Ui.Logo.*`.

-}

import Html exposing (Html)
import Svg exposing (circle, path, rect, svg)
import Svg.Attributes exposing (class, cx, cy, d, fill, height, r, rx, stroke, strokeLinecap, strokeLinejoin, strokeWidth, viewBox, width, x, y)


{-| Every glyph the library ships. Constructors are stable names; the
`view` function owns the geometry, so an icon can be redesigned without
touching call sites.
-}
type Icon
    = Clear
    | Chevron
    | Close
    | Check
    | Copy
    | ExternalLink
    | List
    | Table
    | Reasoning
    | Vision
    | CreditCard
    | ErrorTail
    | ToastSuccess
    | ToastInfo
    | ToastWarn
    | ToastError
    | ArrowLeft
    | Search
    | Page
    | Heading
    | Burst


{-| Render an icon at its natural size, sized by the surrounding CSS
where a component wants a different one.
-}
view : Icon -> Html msg
view icon =
    case icon of
        Clear ->
            clear (width "24") (height "24")

        Chevron ->
            chevron (width "24") (height "24")

        Close ->
            close (width "24") (height "24")

        Check ->
            check (width "24") (height "24")

        Copy ->
            copy (width "24") (height "24")

        ExternalLink ->
            externalLink (width "24") (height "24")

        List ->
            list (width "24") (height "24")

        Table ->
            table (width "24") (height "24")

        Reasoning ->
            reasoning (width "24") (height "24")

        Vision ->
            vision (width "24") (height "24")

        CreditCard ->
            creditCard (width "24") (height "24")

        ErrorTail ->
            errorTail (width "77") (height "77")

        ToastSuccess ->
            toastSuccess (width "24") (height "24")

        ToastInfo ->
            toastInfo (width "24") (height "24")

        ToastWarn ->
            toastWarn (width "24") (height "24")

        ToastError ->
            toastError (width "24") (height "24")

        ArrowLeft ->
            arrowLeft (width "24") (height "24")

        Search ->
            search (width "24") (height "24")

        Page ->
            page (width "24") (height "24")

        Heading ->
            heading (width "24") (height "24")

        Burst ->
            burst (width "24")


{-| Render an icon at an explicit pixel size on both axes.
-}
viewSize : Int -> Icon -> Html msg
viewSize px icon =
    let
        size =
            width (String.fromInt px)

        sizeHeight =
            height (String.fromInt px)
    in
    case icon of
        Clear ->
            clear size sizeHeight

        Chevron ->
            chevron size sizeHeight

        Close ->
            close size sizeHeight

        Check ->
            check size sizeHeight

        Copy ->
            copy size sizeHeight

        ExternalLink ->
            externalLink size sizeHeight

        List ->
            list size sizeHeight

        Table ->
            table size sizeHeight

        Reasoning ->
            reasoning size sizeHeight

        Vision ->
            vision size sizeHeight

        CreditCard ->
            creditCard size sizeHeight

        ErrorTail ->
            errorTail size sizeHeight

        ToastSuccess ->
            toastSuccess size sizeHeight

        ToastInfo ->
            toastInfo size sizeHeight

        ToastWarn ->
            toastWarn size sizeHeight

        ToastError ->
            toastError size sizeHeight

        ArrowLeft ->
            arrowLeft size sizeHeight

        Search ->
            search size sizeHeight

        Page ->
            page size sizeHeight

        Heading ->
            heading size sizeHeight

        Burst ->
            burst size


stroked : List (Html.Attribute msg) -> String -> List (Svg.Svg msg) -> Html msg
stroked attributes box children =
    svg
        ([ fill "none"
         , stroke "currentColor"
         , strokeLinecap "round"
         , strokeLinejoin "round"
         , strokeWidth "2"
         , viewBox box
         ]
            ++ attributes
        )
        children


clear : Html.Attribute msg -> Html.Attribute msg -> Html msg
clear w h =
    stroked
        [ class "clear-icon", w, h ]
        "0 0 24 24"
        [ circle [ cx "12", cy "12", r "10" ] []
        , path [ d "M16 8 8 16" ] []
        , path [ d "M8 8l8 8" ] []
        ]


chevron : Html.Attribute msg -> Html.Attribute msg -> Html msg
chevron w h =
    stroked
        [ class "chevron", w, h ]
        "0 0 24 24"
        [ path [ d "M6.3 8.9 12 14.6 17.7 8.9" ] [] ]


close : Html.Attribute msg -> Html.Attribute msg -> Html msg
close w h =
    stroked
        [ class "close-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M17.7 6.3 6.3 17.7" ] []
        , path [ d "M6.3 6.3 17.7 17.7" ] []
        ]


check : Html.Attribute msg -> Html.Attribute msg -> Html msg
check w h =
    stroked
        [ class "check-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M4.3 10.9 10 16.6 19.9 6.7" ] [] ]


search : Html.Attribute msg -> Html.Attribute msg -> Html msg
search w h =
    stroked
        [ class "search-icon", w, h ]
        "0 0 24 24"
        [ circle [ cx "10.5", cy "10.5", r "6.5" ] []
        , path [ d "M15.5 15.5 21 21" ] []
        ]


copy : Html.Attribute msg -> Html.Attribute msg -> Html msg
copy w h =
    svg
        [ class "copy-icon", w, h, fill "currentColor", viewBox "0 0 24 24" ]
        [ path
            [ d "M6.9998 6V3C6.9998 2.44772 7.44752 2 7.9998 2H19.9998C20.5521 2 20.9998 2.44772 20.9998 3V17C20.9998 17.5523 20.5521 18 19.9998 18H16.9998V20.9991C16.9998 21.5519 16.5499 22 15.993 22H4.00666C3.45059 22 3 21.5554 3 20.9991L3.0026 7.00087C3.0027 6.44811 3.45264 6 4.00942 6H6.9998ZM5.00242 8L5.00019 20H14.9998V8H5.00242ZM8.9998 6H16.9998V16H18.9998V4H8.9998V6Z" ]
            []
        ]


externalLink : Html.Attribute msg -> Html.Attribute msg -> Html msg
externalLink w h =
    stroked
        [ class "external-link-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M10 7H6a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h9a2 2 0 0 0 2-2v-4" ] []
        , path [ d "M14 4h6v6" ] []
        , path [ d "M10.5 13.5 20 4" ] []
        ]


list : Html.Attribute msg -> Html.Attribute msg -> Html msg
list w h =
    stroked
        [ class "list-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M4.5 5h.01M4.5 12h.01M4.5 19h.01M8 5h13M8 12h13M8 19h13" ] [] ]


page : Html.Attribute msg -> Html.Attribute msg -> Html msg
page w h =
    stroked
        [ class "page-icon", w, h ]
        "0 0 24 24"
        [ path
            [ d "M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z" ]
            []
        , path [ d "M14 3v5h5" ] []
        ]


heading : Html.Attribute msg -> Html.Attribute msg -> Html msg
heading w h =
    stroked
        [ class "heading-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M9.5 4 8 20M16 4l-1.5 16M4 9h16M3 15h16" ] [] ]


table : Html.Attribute msg -> Html.Attribute msg -> Html msg
table w h =
    stroked
        [ class "table-icon", w, h ]
        "0 0 24 24"
        [ rect [ x "3", y "3", width "7.5", height "7.5", rx "1.5" ] []
        , rect [ x "13.5", y "3", width "7.5", height "7.5", rx "1.5" ] []
        , rect [ x "3", y "13.5", width "7.5", height "7.5", rx "1.5" ] []
        , rect [ x "13.5", y "13.5", width "7.5", height "7.5", rx "1.5" ] []
        ]


reasoning : Html.Attribute msg -> Html.Attribute msg -> Html msg
reasoning w h =
    stroked
        [ class "reasoning-icon", w, h ]
        "0 0 24 24"
        [ path
            [ d "M12 4c.8 4.4 3.2 6.8 7.6 7.6-4.4.8-6.8 3.2-7.6 7.6-.8-4.4-3.2-6.8-7.6-7.6C8.8 10.8 11.2 8.4 12 4Z" ]
            []
        ]


vision : Html.Attribute msg -> Html.Attribute msg -> Html msg
vision w h =
    stroked
        [ class "vision-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M12 4c5 0 9 3.6 9.8 8-.8 4.4-4.8 8-9.8 8s-9-3.6-9.8-8C3 7.6 7 4 12 4Z" ] []
        , circle [ cx "12", cy "12", r "3.5" ] []
        ]


creditCard : Html.Attribute msg -> Html.Attribute msg -> Html msg
creditCard w h =
    stroked
        [ class "card-icon", w, h ]
        "0 0 24 24"
        [ rect [ x "3", y "4", width "18", height "16", rx "2" ] []
        , path [ d "M3 10h18" ] []
        , path [ d "M15 16h2" ] []
        ]


errorTail : Html.Attribute msg -> Html.Attribute msg -> Html msg
errorTail w h =
    svg
        [ class "tail", w, h, viewBox "0 0 77 77" ]
        [ path [ d "M0 77V0H77L0 77Z" ] [] ]


toastSuccess : Html.Attribute msg -> Html.Attribute msg -> Html msg
toastSuccess w h =
    stroked
        [ class "toast-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M4 12.5l5 5L20 6.5" ] [] ]


toastInfo : Html.Attribute msg -> Html.Attribute msg -> Html msg
toastInfo w h =
    stroked
        [ class "toast-icon", w, h ]
        "0 0 24 24"
        [ circle [ cx "12", cy "12", r "9" ] []
        , path [ d "M12 8h.01" ] []
        , path [ d "M12 11v6" ] []
        ]


toastWarn : Html.Attribute msg -> Html.Attribute msg -> Html msg
toastWarn w h =
    stroked
        [ class "toast-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M12 4 3.1 19.4a1 1 0 0 0 .9 1.6h16a1 1 0 0 0 .9-1.6L12 4Z" ] []
        , path [ d "M12 10v4" ] []
        , path [ d "M12 17h.01" ] []
        ]


toastError : Html.Attribute msg -> Html.Attribute msg -> Html msg
toastError w h =
    stroked
        [ class "toast-icon", w, h ]
        "0 0 24 24"
        [ path [ d "M6 6l12 12" ] []
        , path [ d "M18 6L6 18" ] []
        ]


arrowLeft : Html.Attribute msg -> Html.Attribute msg -> Html msg
arrowLeft w h =
    stroked
        [ class "arrow-left", w, h ]
        "0 0 24 24"
        [ path [ d "M20 12H4" ] []
        , path [ d "M12.5 4.9 4 12l8.5 7.1" ] []
        ]


burst : Html.Attribute msg -> Html msg
burst size =
    svg
        [ class "burst-icon", size, fill "currentColor", viewBox "0 0 141 141" ]
        [ path
            [ d "M67.049 1.726c1.317-2.301 4.635-2.301 5.953 0l2.652 4.635a3.43 3.43 0 0 0 5.411.712l3.762-3.79c1.868-1.882 5.074-1.023 5.75 1.54l1.363 5.164a3.43 3.43 0 0 0 5.042 2.089l4.615-2.688c2.291-1.334 5.165.325 5.155 2.977l-.02 5.34a3.43 3.43 0 0 0 4.33 3.322l5.153-1.401c2.559-.696 4.906 1.65 4.21 4.21l-1.402 5.152a3.43 3.43 0 0 0 3.322 4.33l5.34-.02c2.652-.01 4.312 2.864 2.977 5.155l-2.688 4.615a3.43 3.43 0 0 0 2.089 5.042l5.163 1.363c2.564.676 3.423 3.882 1.541 5.75l-3.79 3.762a3.43 3.43 0 0 0 .712 5.41l4.635 2.654c2.302 1.317 2.302 4.635 0 5.953l-4.635 2.652a3.43 3.43 0 0 0-.712 5.411l3.79 3.762c1.882 1.868 1.023 5.074-1.541 5.75l-5.163 1.363a3.43 3.43 0 0 0-2.089 5.042l2.688 4.615c1.335 2.291-.325 5.165-2.977 5.155l-5.34-.02a3.43 3.43 0 0 0-3.322 4.33l1.402 5.153c.696 2.559-1.651 4.906-4.21 4.21l-5.153-1.402a3.43 3.43 0 0 0-4.33 3.322l.02 5.34c.01 2.652-2.864 4.312-5.155 2.977l-4.615-2.688a3.43 3.43 0 0 0-5.042 2.089l-1.363 5.163c-.676 2.564-3.882 3.423-5.75 1.541l-3.762-3.79a3.43 3.43 0 0 0-5.41.712l-2.653 4.635c-1.317 2.302-4.636 2.302-5.953 0l-2.653-4.635a3.43 3.43 0 0 0-5.411-.712l-3.762 3.79c-1.868 1.882-5.074 1.023-5.75-1.541l-1.363-5.163a3.43 3.43 0 0 0-5.042-2.089l-4.615 2.688c-2.291 1.335-5.165-.325-5.155-2.977l.02-5.34a3.43 3.43 0 0 0-4.33-3.322l-5.153 1.402c-2.559.696-4.905-1.651-4.21-4.21l1.402-5.153a3.43 3.43 0 0 0-3.322-4.33l-5.34.02c-2.652.01-4.311-2.864-2.977-5.155l2.688-4.615a3.43 3.43 0 0 0-2.089-5.042l-5.163-1.363c-2.564-.676-3.423-3.882-1.541-5.75l3.79-3.762a3.43 3.43 0 0 0-.712-5.41l-4.635-2.653c-2.301-1.317-2.301-4.636 0-5.953l4.635-2.653a3.43 3.43 0 0 0 .712-5.411l-3.79-3.762c-1.882-1.868-1.023-5.074 1.54-5.75l5.164-1.363a3.43 3.43 0 0 0 2.089-5.042l-2.688-4.615c-1.334-2.291.325-5.165 2.977-5.155l5.34.02a3.43 3.43 0 0 0 3.322-4.33l-1.401-5.153c-.696-2.559 1.65-4.905 4.21-4.21l5.152 1.402a3.43 3.43 0 0 0 4.33-3.322l-.02-5.34c-.01-2.652 2.864-4.311 5.155-2.977l4.615 2.688a3.43 3.43 0 0 0 5.042-2.089l1.363-5.163c.676-2.564 3.882-3.423 5.75-1.541l3.762 3.79a3.43 3.43 0 0 0 5.41-.712z" ]
            []
        ]

