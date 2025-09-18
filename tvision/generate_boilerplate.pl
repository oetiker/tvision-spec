#!/usr/bin/perl
use strict;
use warnings;

# Types that embed TViewCore directly
my @view_core_types = qw(
    TButton TCheckBox TIndicator TStaticText TFrame
    TInputLine TScrollBar TStatusLine TMenuBar TMenuView
    TListViewer TScroller TCluster THistory TRadioButton
    TBackground
);

# Types that embed TGroupCore directly
# These need Remove and Unlock in addition to base methods
my @group_core_types = qw(
    TWindow TDeskTop TRadioButtons TProgramCore
);

# Types that embed indirectly with value embedding
my @indirect_value_types = qw(
    TMemo THistoryViewer THistoryWindow TListBox TParamText
);

sub generate_for_type {
    my ($type, $receiver, $is_group_core) = @_;
    my $type_ptr = "*$type";

    print "\n// ============ $type forced implementations ============\n\n";

    # Check if type needs custom SetState (we'll mark these with a comment)
    my @custom_setstate = qw(TButton TWindow TInputLine TListViewer TCluster TRadioButton TFrame TScroller TCheckBox);
    if (grep { $_ eq $type } @custom_setstate) {
        print "// $type has CUSTOM SetState implementation - DO NOT REPLACE\n";
        print "// func ($receiver $type_ptr) SetState(flags StateFlags, enable bool) { ... custom logic ... }\n\n";
    } else {
        print "// SetState implements TView interface\n";
        print "func ($receiver $type_ptr) SetState(flags StateFlags, enable bool) {\n";
        print "\t${receiver}.setStateHelper($receiver, flags, enable)\n";
        print "}\n\n";
    }

    print "// Focus implements TView interface\n";
    print "func ($receiver $type_ptr) Focus() bool {\n";
    print "\treturn ${receiver}.focusHelper($receiver)\n";
    print "}\n\n";

    print "// Locate implements TView interface\n";
    print "func ($receiver $type_ptr) Locate(bounds TRect) {\n";
    print "\t${receiver}.locateHelper($receiver, bounds)\n";
    print "}\n\n";

    print "// DragView implements TView interface\n";
    print "func ($receiver $type_ptr) DragView(event *TEvent, mode byte, limits TRect, minSize, maxSize TPoint) {\n";
    print "\t${receiver}.dragViewHelper($receiver, event, mode, limits, minSize, maxSize)\n";
    print "}\n\n";

    print "// Show implements TView interface\n";
    print "func ($receiver $type_ptr) Show() {\n";
    print "\t${receiver}.showHelper($receiver)\n";
    print "}\n\n";

    print "// Hide implements TView interface\n";
    print "func ($receiver $type_ptr) Hide() {\n";
    print "\t${receiver}.hideHelper($receiver)\n";
    print "}\n\n";

    print "// BlockCursor implements TView interface\n";
    print "func ($receiver $type_ptr) BlockCursor() {\n";
    print "\t${receiver}.blockCursorHelper($receiver)\n";
    print "}\n\n";

    print "// NormalCursor implements TView interface\n";
    print "func ($receiver $type_ptr) NormalCursor() {\n";
    print "\t${receiver}.normalCursorHelper($receiver)\n";
    print "}\n\n";

    print "// ShutDown implements TView interface\n";
    print "func ($receiver $type_ptr) ShutDown() {\n";
    print "\t${receiver}.shutDownHelper($receiver)\n";
    print "}\n";

    # Add Remove and Unlock for TGroupCore embedders
    if ($is_group_core) {
        print "\n// Remove implements TGroup interface\n";
        print "func ($receiver $type_ptr) Remove(view TView) {\n";
        print "\t${receiver}.removeHelper($receiver, view)\n";
        print "}\n\n";

        print "// Unlock implements TGroup interface\n";
        print "func ($receiver $type_ptr) Unlock() {\n";
        print "\t${receiver}.unlockHelper($receiver)\n";
        print "}\n";
    }
}

# Generate for TViewCore embedders
foreach my $type (@view_core_types) {
    my $receiver = lc(substr($type, 1, 1));
    # Special cases for receiver names
    $receiver = "il" if $type eq "TInputLine";
    $receiver = "sb" if $type eq "TScrollBar";
    $receiver = "sl" if $type eq "TStatusLine";
    $receiver = "lv" if $type eq "TListViewer";
    $receiver = "rb" if $type eq "TRadioButton";
    $receiver = "st" if $type eq "TStaticText";
    $receiver = "cb" if $type eq "TCheckBox";
    
    generate_for_type($type, $receiver, 0);
}

# Generate for TGroupCore embedders
foreach my $type (@group_core_types) {
    my $receiver = lc(substr($type, 1, 1));
    $receiver = "d" if $type eq "TDeskTop";
    $receiver = "p" if $type eq "TProgramCore";
    $receiver = "rg" if $type eq "TRadioButtons";

    generate_for_type($type, $receiver, 1);  # Pass 1 for is_group_core
}

# Generate for indirect value embedders
foreach my $type (@indirect_value_types) {
    my $receiver = lc(substr($type, 1, 1));
    $receiver = "hv" if $type eq "THistoryViewer";
    $receiver = "hw" if $type eq "THistoryWindow";
    $receiver = "lb" if $type eq "TListBox";
    $receiver = "pt" if $type eq "TParamText";
    
    generate_for_type($type, $receiver, 0);
}

print "\n// ============ END OF BOILERPLATE ============\n";
